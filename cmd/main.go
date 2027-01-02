package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/utils/clock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	kustomizev1 "github.com/fluxcd/kustomize-controller/api/v1"
	sourcev1 "github.com/fluxcd/source-controller/api/v1"

	previewv1 "github.com/fredericrous/homelab-preview-operator/api/v1"
	"github.com/fredericrous/homelab-preview-operator/internal/controller"
	"github.com/fredericrous/homelab-preview-operator/internal/enrichment"
	"github.com/fredericrous/homelab-preview-operator/internal/forgecomment"
	"github.com/fredericrous/homelab-preview-operator/internal/githubapp"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(kustomizev1.AddToScheme(scheme))
	utilruntime.Must(sourcev1.AddToScheme(scheme))
	utilruntime.Must(previewv1.AddToScheme(scheme))
}

// optionalSecretRef parses a namespace/name flag value; an empty value is the
// zero reference. A malformed value is an error.
func optionalSecretRef(flagName, value string) (types.NamespacedName, error) {
	if value == "" {
		return types.NamespacedName{}, nil
	}
	return parseNamespacedName(flagName, value)
}

// operatorFlags holds the command-line configuration.
type operatorFlags struct {
	metricsAddr          string
	enableLeaderElection bool
	probeAddr            string
	previewDomain        string
	gitRepo              string
	gitProvider          string
	gitAPIBaseURL        string
	probeImage           string
	cveEnrichmentURL     string
	githubAppSecret      string
	forgeTokenSecret     string
	githubAPIBaseURL     string
	checkRunRepoPrefix   string
}

// parseFlags registers and parses the operator's flags.
func parseFlags() (*operatorFlags, zap.Options) {
	flags := &operatorFlags{}
	flag.StringVar(&flags.metricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&flags.probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&flags.enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.StringVar(&flags.previewDomain, "preview-domain", "daddyshome.fr", "The domain for preview URLs.")
	flag.StringVar(&flags.gitRepo, "github-repo", "fredericrous/homelab", "The repository (owner/repo) for posting PR comments.")
	flag.StringVar(&flags.gitProvider, "git-provider", forgecomment.ProviderGitHub,
		"The forge API flavour to post PR comments with: github or gitea (Forgejo speaks the Gitea API).")
	flag.StringVar(&flags.gitAPIBaseURL, "git-api-base-url", "",
		"The forge API base URL. Defaults to https://api.github.com for github, "+
			"and for gitea to the host of the Flux GitRepository the preview syncs from.")
	flag.StringVar(&flags.probeImage, "probe-image", "curlimages/curl:8.11.1",
		"The image the PreviewCheck http probe Job runs. It only needs curl and a POSIX shell.")
	flag.StringVar(&flags.cveEnrichmentURL, "cve-enrichment-url", "",
		"KEV/EPSS enrichment endpoint (cluster-vision POST /api/cve/enrichment). "+
			"Empty makes the PreviewCheck trivy check fail closed rather than read an unenriched scan as clean.")
	flag.StringVar(&flags.githubAppSecret, "github-app-secret", "",
		"namespace/name of the Secret holding the GitHub App credentials (githubAppID, "+
			"githubAppInstallationID, githubAppPrivateKey) used to publish MigrationCheck verdicts as check runs. "+
			"Empty disables reporting. The Secret is chosen here, never by a CR.")
	flag.StringVar(&flags.forgeTokenSecret, "forge-token-secret", "",
		"namespace/name of the Secret holding the forge token for the PR comment (keys password, then token); "+
			"a reference, never the token; chosen here, never by a CR; empty disables PR comments")
	flag.StringVar(&flags.githubAPIBaseURL, "github-api-base-url", githubapp.DefaultBaseURL,
		"GitHub API base URL for check runs.")
	flag.StringVar(&flags.checkRunRepoPrefix, "check-run-repo-prefix", "",
		"Only MigrationChecks whose spec.report.repo starts with this prefix (e.g. \"owner/\") may publish check runs. "+
			"Empty allows any repository the App is installed on.")

	opts := zap.Options{
		Development: true,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	return flags, opts
}

func main() {
	if err := run(); err != nil {
		var se *setupError
		if errors.As(err, &se) {
			setupLog.Error(se.err, se.msg, se.kv...)
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

// setupError is a failure main reports through the setup logger.
type setupError struct {
	msg string
	err error
	kv  []any
}

func (e *setupError) Error() string { return e.msg + ": " + e.err.Error() }
func (e *setupError) Unwrap() error { return e.err }

func setupFail(err error, msg string, kv ...any) error {
	return &setupError{msg: msg, err: err, kv: kv}
}

// run builds and starts the manager. It returns the first failure; main is the
// only place that exits.
func run() error {
	flags, opts := parseFlags()

	githubAppSecretRef, err := optionalSecretRef("--github-app-secret", flags.githubAppSecret)
	if err != nil {
		return err
	}
	forgeTokenSecretRef, err := optionalSecretRef("--forge-token-secret", flags.forgeTokenSecret)
	if err != nil {
		return err
	}

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	restConfig := ctrl.GetConfigOrDie()

	mgr, err := ctrl.NewManager(restConfig, ctrl.Options{
		Scheme:                 scheme,
		LeaderElection:         flags.enableLeaderElection,
		LeaderElectionID:       "preview-operator.homelab.io",
		HealthProbeBindAddress: flags.probeAddr,
		// Previously the flag was parsed and then ignored, so the metrics
		// endpoint always bound controller-runtime's default. Nothing scraped
		// it, so nothing noticed.
		Metrics: metricsserver.Options{BindAddress: flags.metricsAddr},
		Cache: cache.Options{
			// Strip managedFields from everything the cache holds. On a cluster
			// with hundreds of Flux-managed objects they are a large fraction of
			// the cached bytes and nothing here ever reads them.
			DefaultTransform: cache.TransformStripManagedFields(),
		},
		Client: client.Options{
			Cache: &client.CacheOptions{
				// Structural enforcement of "no Job/Pod informers": the
				// PreviewCheck reconciler polls the handful of Jobs it creates
				// by RequeueAfter, and caching every Job and Pod in the cluster
				// to watch four of them would cost far more memory than the
				// polling costs API calls.
				DisableFor: []client.Object{&batchv1.Job{}, &corev1.Pod{}, &networkingv1.NetworkPolicy{}},
			},
		},
	})
	if err != nil {
		return setupFail(err, "unable to start manager")
	}

	if err := registerControllers(mgr, restConfig, flags, githubAppSecretRef, forgeTokenSecretRef); err != nil {
		return err
	}

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return setupFail(err, "unable to set up health check")
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return setupFail(err, "unable to set up ready check")
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		return setupFail(err, "problem running manager")
	}
	return nil
}

// registerControllers wires the three reconcilers into the manager and returns
// the first failure.
func registerControllers(manager ctrl.Manager, restConfig *rest.Config, flags *operatorFlags, githubAppSecretRef, forgeTokenSecretRef types.NamespacedName) error {
	var err error
	if err = (&controller.KustomizationReconciler{
		Client:        manager.GetClient(),
		Log:           ctrl.Log.WithName("controllers").WithName("Kustomization"),
		Scheme:        manager.GetScheme(),
		PreviewDomain: flags.previewDomain,
		GitRepo:       flags.gitRepo,
		GitProvider:   flags.gitProvider,
		GitAPIBaseURL: flags.gitAPIBaseURL,

		ForgeTokenSecret: forgeTokenSecretRef,
	}).SetupWithManager(manager); err != nil {
		return setupFail(err, "unable to create controller", "controller", "Kustomization")
	}

	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return setupFail(err, "unable to build a clientset for reading check job logs")
	}

	if forgeTokenSecretRef.Name == "" {
		setupLog.Info("no --forge-token-secret configured; PR comments are disabled")
	}

	// A nil reporter is meaningful: MigrationCheck verdicts stay in status only.
	var reporter controller.CheckRunReporter
	if githubAppSecretRef.Name != "" {
		reporter = &controller.GitHubAppReporter{
			Reader:     manager.GetClient(),
			SecretRef:  githubAppSecretRef,
			API:        githubapp.NewClient(flags.githubAPIBaseURL, nil, nil),
			RepoPrefix: flags.checkRunRepoPrefix,
		}
	} else {
		setupLog.Info("no --github-app-secret configured; MigrationCheck verdicts will not be reported as check runs")
	}

	if err = (&controller.MigrationCheckReconciler{
		Client:     manager.GetClient(),
		Log:        ctrl.Log.WithName("controllers").WithName("MigrationCheck"),
		Scheme:     manager.GetScheme(),
		Clock:      clock.RealClock{},
		Logs:       controller.NewPodLogTailer(clientset),
		ProbeImage: flags.probeImage,
		Reporter:   reporter,
	}).SetupWithManager(manager); err != nil {
		return setupFail(err, "unable to create controller", "controller", "MigrationCheck")
	}

	// A nil enricher is meaningful, not an error: the trivy check fails closed
	// rather than treating an unenriched scan as clean.
	var enricher enrichment.CVEEnricher
	if c := enrichment.New(flags.cveEnrichmentURL); c != nil {
		enricher = c
	} else {
		setupLog.Info("no --cve-enrichment-url configured; PreviewCheck trivy checks will be inconclusive")
	}

	if err = (&controller.PreviewCheckReconciler{
		Client:        manager.GetClient(),
		Log:           ctrl.Log.WithName("controllers").WithName("PreviewCheck"),
		Logs:          controller.NewPodLogTailer(clientset),
		Clock:         clock.RealClock{},
		Recorder:      manager.GetEventRecorderFor("previewcheck"),
		PreviewDomain: flags.previewDomain,
		ProbeImage:    flags.probeImage,
		Enricher:      enricher,
	}).SetupWithManager(manager); err != nil {
		return setupFail(err, "unable to create controller", "controller", "PreviewCheck")
	}
	return nil
}

// parseNamespacedName reads a "namespace/name" flag value. Both parts must be
// non-empty and the name must not contain a '/'.
func parseNamespacedName(flagName, value string) (types.NamespacedName, error) {
	namespace, name, found := strings.Cut(value, "/")
	if !found || namespace == "" || name == "" || strings.Contains(name, "/") {
		return types.NamespacedName{}, fmt.Errorf(
			"%s: bad value %q, want namespace/name such as preview-system/forgejo-git-token", flagName, value)
	}
	return types.NamespacedName{Namespace: namespace, Name: name}, nil
}

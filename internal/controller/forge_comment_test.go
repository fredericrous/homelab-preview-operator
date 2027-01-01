package controller

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	kustomizev1 "github.com/fluxcd/kustomize-controller/api/v1"
	sourcev1 "github.com/fluxcd/source-controller/api/v1"

	"github.com/fredericrous/homelab-preview-operator/internal/forgecomment"
)

func forgeScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := corev1.AddToScheme(s); err != nil {
		t.Fatalf("adding corev1 to scheme: %v", err)
	}
	if err := sourcev1.AddToScheme(s); err != nil {
		t.Fatalf("adding sourcev1 to scheme: %v", err)
	}
	if err := kustomizev1.AddToScheme(s); err != nil {
		t.Fatalf("adding kustomizev1 to scheme: %v", err)
	}
	return s
}

func TestShouldPostComment(t *testing.T) {
	ref := types.NamespacedName{Namespace: "preview-system", Name: "forgejo-git-token"}
	tests := []struct {
		name        string
		gitRepo     string
		ref         types.NamespacedName
		annotations map[string]string
		want        bool
	}{
		{"owed", "owner/repo", ref, map[string]string{}, true},
		{"no token Secret named: comments off", "owner/repo", types.NamespacedName{}, map[string]string{}, false},
		{"no repo", "", ref, map[string]string{}, false},
		{"already posted", "owner/repo", ref, map[string]string{PRCommentedAnnotation: "true"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &KustomizationReconciler{GitRepo: tt.gitRepo, ForgeTokenSecret: tt.ref}
			if got := r.shouldPostComment(tt.annotations); got != tt.want {
				t.Errorf("shouldPostComment() = %v, want %v", got, tt.want)
			}
		})
	}
}

// previewKustomization builds a preview Kustomization pointing at a Flux
// GitRepository source.
func previewKustomization(sourceName, sourceNamespace string) *kustomizev1.Kustomization {
	return &kustomizev1.Kustomization{
		ObjectMeta: metav1.ObjectMeta{Name: "myapp", Namespace: "preview-pr-7"},
		Spec: kustomizev1.KustomizationSpec{
			SourceRef: kustomizev1.CrossNamespaceSourceReference{
				Kind:      sourcev1.GitRepositoryKind,
				Name:      sourceName,
				Namespace: sourceNamespace,
			},
		},
	}
}

func TestForgeConfigDefaultsToGitHub(t *testing.T) {
	r := &KustomizationReconciler{GitRepo: "fredericrous/homelab"}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system"))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.Provider != forgecomment.ProviderGitHub {
		t.Errorf("expected provider %q, got %q", forgecomment.ProviderGitHub, cfg.Provider)
	}
	// GitHub resolves its default base URL in the client, not here.
	if cfg.APIBaseURL != "" {
		t.Errorf("expected no base URL, got %q", cfg.APIBaseURL)
	}
	if cfg.Repo != "fredericrous/homelab" {
		t.Errorf("unexpected repo %q", cfg.Repo)
	}
}

func TestForgeConfigGiteaDerivesBaseURLFromSource(t *testing.T) {
	source := &sourcev1.GitRepository{
		ObjectMeta: metav1.ObjectMeta{Name: "flux-system", Namespace: "flux-system"},
		Spec:       sourcev1.GitRepositorySpec{URL: "https://git.daddyshome.fr/fredericrous/homelab.git"},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(source).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: forgecomment.ProviderGitea}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system"))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.APIBaseURL != "https://git.daddyshome.fr" {
		t.Errorf("expected derived base URL, got %q", cfg.APIBaseURL)
	}
}

func TestForgeConfigGiteaSourceRefDefaultsToKustomizationNamespace(t *testing.T) {
	source := &sourcev1.GitRepository{
		ObjectMeta: metav1.ObjectMeta{Name: "app-src", Namespace: "preview-pr-7"},
		Spec:       sourcev1.GitRepositorySpec{URL: "ssh://git@git.daddyshome.fr:2222/fredericrous/homelab.git"},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(source).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: forgecomment.ProviderGitea}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("app-src", ""))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.APIBaseURL != "https://git.daddyshome.fr" {
		t.Errorf("expected derived base URL, got %q", cfg.APIBaseURL)
	}
}

func TestForgeConfigExplicitBaseURLSkipsSourceLookup(t *testing.T) {
	// No GitRepository exists: an explicit base URL must short-circuit the lookup.
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).Build()
	r := &KustomizationReconciler{
		Client:        c,
		GitRepo:       "fredericrous/homelab",
		GitProvider:   forgecomment.ProviderGitea,
		GitAPIBaseURL: "https://forge.example.com/api/v1",
	}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system"))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.APIBaseURL != "https://forge.example.com/api/v1" {
		t.Errorf("expected the configured base URL, got %q", cfg.APIBaseURL)
	}
}

func TestForgeConfigGiteaMissingSource(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: forgecomment.ProviderGitea}

	if _, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system")); err == nil {
		t.Fatal("expected an error when the GitRepository is absent")
	}
}

func TestForgeConfigGiteaNonGitSource(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: forgecomment.ProviderGitea}

	ks := previewKustomization("charts", "flux-system")
	ks.Spec.SourceRef.Kind = "OCIRepository"

	if _, err := r.forgeConfig(context.Background(), ks); err == nil {
		t.Fatal("expected an error for a non-GitRepository source")
	}
}

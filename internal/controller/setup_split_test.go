package controller

// Characterization of PreviewHandler.setupConfigVolume (snapshot mode) and setupS3Proxy: every
// client call, every written object, every log line and the returned error, compared to golden
// files. Regenerate with: go test ./internal/controller/ -run TestSetupSplit -update

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/go-logr/logr/funcr"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	v1 "github.com/fredericrous/homelab-preview-operator/api/v1"
)

var updateSetupSplit = flag.Bool("update", false, "regenerate the setup split golden files")

// splitScenario is one starting state and the function run over it.
type splitScenario struct {
	name    string
	domain  string
	objects func() []client.Object
	run     func(context.Context, *PreviewHandler) error
	// betweenRuns, when set, makes the recorded run a rerun: the function first runs once
	// unrecorded, then betweenRuns edits the stored state.
	betweenRuns func(*testing.T, client.Client)
	// swallowedKind names the kind whose first Get failure the function ignores.
	swallowedKind string
}

// splitFault fails the nth call (from 1) of verb; the zero value fails nothing.
type splitFault struct {
	verb string
	nth  int
}

type splitCall struct{ verb, kind string }

type splitRecorder struct {
	trace    strings.Builder
	seen     map[splitCall]int
	counts   map[string]int
	fault    splitFault
	injected error
	failed   *splitCall
	// failedFirst reports that the failed call was the first of its verb and kind.
	failedFirst bool
}

func (r *splitRecorder) reset(fault splitFault) {
	r.trace.Reset()
	r.seen = map[splitCall]int{}
	r.counts = map[string]int{}
	r.fault = fault
	r.failed = nil
	r.failedFirst = false
}

// call records one client call and returns the injected error when it is the faulted one.
func (r *splitRecorder) call(c client.Client, verb string, obj runtime.Object, namespace, name string) error {
	gvk, err := apiutil.GVKForObject(obj, c.Scheme())
	if err != nil {
		return err
	}
	recorded := splitCall{verb: verb, kind: gvk.Kind}
	r.seen[recorded]++
	r.counts[verb]++
	fmt.Fprintf(&r.trace, "call %s %s %s/%s\n", verb, gvk.Kind, namespace, name)
	if r.fault.verb == verb && r.fault.nth == r.counts[verb] {
		r.failed = &recorded
		r.failedFirst = r.seen[recorded] == 1
		fmt.Fprintf(&r.trace, "  injected failure\n")
		return r.injected
	}
	return nil
}

// write records a Create or Update with the object as the caller passed it.
func (r *splitRecorder) write(c client.Client, verb string, obj client.Object) error {
	body, err := json.MarshalIndent(obj, "  ", "  ")
	if err != nil {
		return err
	}
	fault := r.call(c, verb, obj, obj.GetNamespace(), obj.GetName())
	fmt.Fprintf(&r.trace, "  %s\n", body)
	return fault
}

// funcs records every call. It also plays the snapshot controller and the Job controller.
func (r *splitRecorder) funcs() interceptor.Funcs {
	return interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if err := r.call(c, "Get", obj, key.Namespace, key.Name); err != nil {
				return err
			}
			return c.Get(ctx, key, obj, opts...)
		},
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if err := r.write(c, "Create", obj); err != nil {
				return err
			}
			if err := c.Create(ctx, obj, opts...); err != nil {
				return err
			}
			if job, ok := obj.(*batchv1.Job); ok {
				succeeded := job.DeepCopy()
				succeeded.Status.Succeeded = 1
				return c.Status().Update(ctx, succeeded)
			}
			return markSnapshotReady(ctx, c, obj)
		},
		Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
			if err := r.write(c, "Update", obj); err != nil {
				return err
			}
			if err := c.Update(ctx, obj, opts...); err != nil {
				return err
			}
			// A fake Update drops the status of an unregistered unstructured type.
			return markSnapshotReady(ctx, c, obj)
		},
		List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if err := r.call(c, "List", list, "", ""); err != nil {
				return err
			}
			return c.List(ctx, list, opts...)
		},
		Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
			if err := r.call(c, "Delete", obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.Delete(ctx, obj, opts...)
		},
		DeleteAllOf: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteAllOfOption) error {
			if err := r.call(c, "DeleteAllOf", obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.DeleteAllOf(ctx, obj, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
			if err := r.call(c, "Patch", obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.Patch(ctx, obj, patch, opts...)
		},
		SubResourceGet: func(ctx context.Context, c client.Client, sub string, obj, subObj client.Object, opts ...client.SubResourceGetOption) error {
			if err := r.call(c, "Get/"+sub, obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.SubResource(sub).Get(ctx, obj, subObj, opts...)
		},
		SubResourceCreate: func(ctx context.Context, c client.Client, sub string, obj, subObj client.Object, opts ...client.SubResourceCreateOption) error {
			if err := r.call(c, "Create/"+sub, obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.SubResource(sub).Create(ctx, obj, subObj, opts...)
		},
		SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
			if err := r.call(c, "Update/"+sub, obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.SubResource(sub).Update(ctx, obj, opts...)
		},
		SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
			if err := r.call(c, "Patch/"+sub, obj, obj.GetNamespace(), obj.GetName()); err != nil {
				return err
			}
			return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
		},
	}
}

func snapshotObject(kind, namespace, name string) *unstructured.Unstructured {
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "snapshot.storage.k8s.io", Version: "v1", Kind: kind})
	obj.SetNamespace(namespace)
	obj.SetName(name)
	return obj
}

// boundContentName is the seeded content every VolumeSnapshot reports as bound.
const boundContentName = "snapcontent-production"

// markSnapshotReady gives a written VolumeSnapshot the status the snapshot controller would.
func markSnapshotReady(ctx context.Context, c client.Client, written client.Object) error {
	if written.GetObjectKind().GroupVersionKind().Kind != "VolumeSnapshot" {
		return nil
	}
	stored := snapshotObject("VolumeSnapshot", written.GetNamespace(), written.GetName())
	if err := c.Get(ctx, client.ObjectKeyFromObject(written), stored); err != nil {
		return err
	}
	if err := unstructured.SetNestedField(stored.Object, true, "status", "readyToUse"); err != nil {
		return err
	}
	if err := unstructured.SetNestedField(stored.Object, boundContentName, "status", "boundVolumeSnapshotContentName"); err != nil {
		return err
	}
	// The snapshot controller also reports restoreSize when the bound content declares one.
	content := snapshotObject("VolumeSnapshotContent", "", boundContentName)
	if err := c.Get(ctx, types.NamespacedName{Name: boundContentName}, content); err != nil {
		return err
	}
	if size := content.GetAnnotations()["test/restore-size"]; size != "" {
		if err := unstructured.SetNestedField(stored.Object, size, "status", "restoreSize"); err != nil {
			return err
		}
	}
	return c.Update(ctx, stored)
}

type splitOutcome struct {
	recorder *splitRecorder
	stored   client.Client
	err      error
}

// runSplitScenario runs one scenario on its own client. It must run inside a synctest bubble,
// where the snapshot and job poll tickers take no wall-clock time.
func runSplitScenario(t *testing.T, scenario splitScenario, fault splitFault) splitOutcome {
	t.Helper()
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, appsv1.AddToScheme, batchv1.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatal(err)
		}
	}
	var objects []client.Object
	if scenario.objects != nil {
		objects = scenario.objects()
	}
	base := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()

	recorder := &splitRecorder{injected: errors.New("injected fault")}
	recorder.reset(splitFault{})
	logger := funcr.New(func(_, args string) { fmt.Fprintf(&recorder.trace, "log %s\n", args) }, funcr.Options{Verbosity: 10})
	handler := NewPreviewHandler(interceptor.NewClient(base, recorder.funcs()), logger, scenario.domain)

	if scenario.betweenRuns != nil {
		if err := scenario.run(t.Context(), handler); err != nil {
			t.Fatalf("unrecorded first run: %v", err)
		}
		scenario.betweenRuns(t, base)
	}
	recorder.reset(fault)
	err := scenario.run(t.Context(), handler)

	returned := "<nil>"
	if err != nil {
		returned = err.Error()
	}
	fmt.Fprintf(&recorder.trace, "returned %s\n", returned)
	if strings.Contains(returned, "timed out waiting") {
		t.Errorf("unintended timeout: %s", returned)
	}
	return splitOutcome{recorder: recorder, stored: base, err: err}
}

func compareSetupSplitGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "setup_split", name+".golden")
	if *updateSetupSplit {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (regenerate with -update): %v", err)
	}
	if got == string(want) {
		return
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	line := 0
	for line < len(gotLines) && line < len(wantLines) && gotLines[line] == wantLines[line] {
		line++
	}
	t.Errorf("trace differs from %s at line %d\nwant: %q\n got: %q", path, line+1,
		strings.Join(wantLines[line:min(line+3, len(wantLines))], "\n"),
		strings.Join(gotLines[line:min(line+3, len(gotLines))], "\n"))
}

// pinSplitScenario pins the unfaulted run and returns how many calls of each verb it made.
func pinSplitScenario(t *testing.T, scenario splitScenario, verify func(*testing.T, splitOutcome)) map[string]int {
	t.Helper()
	var counts map[string]int
	synctest.Test(t, func(t *testing.T) {
		outcome := runSplitScenario(t, scenario, splitFault{})
		if outcome.err != nil {
			t.Errorf("unfaulted run failed: %v", outcome.err)
		}
		compareSetupSplitGolden(t, scenario.name, outcome.recorder.trace.String())
		if verify != nil {
			verify(t, outcome)
		}
		counts = outcome.recorder.counts
	})
	return counts
}

// testSplitScenario pins the unfaulted run, then fails each Create, Update and Get of it in turn.
func testSplitScenario(t *testing.T, scenario splitScenario, verify func(*testing.T, splitOutcome)) {
	t.Run(scenario.name, func(t *testing.T) {
		t.Parallel()
		counts := pinSplitScenario(t, scenario, verify)
		for _, verb := range []string{"Create", "Update", "Get"} {
			for nth := 1; nth <= counts[verb]; nth++ {
				fault := splitFault{verb: verb, nth: nth}
				name := fmt.Sprintf("%s_fail_%s_%d", scenario.name, strings.ToLower(verb), nth)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					synctest.Test(t, func(t *testing.T) {
						checkSplitFault(t, scenario, fault, name)
					})
				})
			}
		}
	})
}

func checkSplitFault(t *testing.T, scenario splitScenario, fault splitFault, name string) {
	t.Helper()
	outcome := runSplitScenario(t, scenario, fault)
	recorder := outcome.recorder
	compareSetupSplitGolden(t, name, recorder.trace.String())
	if recorder.failed == nil {
		t.Fatalf("fault %s #%d never fired", fault.verb, fault.nth)
	}
	swallowed := fault.verb == "Get" && recorder.failed.kind == scenario.swallowedKind && recorder.failedFirst
	switch {
	case swallowed:
		if outcome.err != nil {
			t.Errorf("want the failure ignored, got %v", outcome.err)
		}
	case !errors.Is(outcome.err, recorder.injected):
		t.Errorf("errors.Is(err, injected) is false: %v", outcome.err)
	}
}

type configVolumeInput struct {
	app, namespace, pr, claim, domain, snapshotClass string
	// restoreSize is the size the production snapshot reports; empty reports none.
	restoreSize string
}

func configVolumeScenario(name string, in configVolumeInput) splitScenario {
	config := &v1.PreviewConfig{Spec: v1.PreviewConfigSpec{ConfigVolume: &v1.ConfigVolumeConfig{
		ClaimName:     in.claim,
		SnapshotClass: in.snapshotClass,
	}}}
	return splitScenario{
		name:          name,
		domain:        in.domain,
		swallowedKind: "Job",
		objects: func() []client.Object {
			content := snapshotObject("VolumeSnapshotContent", "", boundContentName)
			content.Object["spec"] = map[string]interface{}{"driver": "rbd.csi.example.test"}
			content.Object["status"] = map[string]interface{}{"snapshotHandle": "handle-0001"}
			if in.restoreSize != "" {
				content.SetAnnotations(map[string]string{"test/restore-size": in.restoreSize})
			}
			deployment := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Namespace: in.namespace, Name: in.app},
				Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
					Volumes: []corev1.Volume{
						claimVolume("config", in.claim),
						claimVolume("media", "unrelated-media"),
					},
				}}},
			}
			return []client.Object{content, deployment}
		},
		run: func(ctx context.Context, h *PreviewHandler) error {
			return h.setupConfigVolume(ctx, in.namespace, in.app, in.pr, config)
		},
	}
}

func claimVolume(name, claim string) corev1.Volume {
	return corev1.Volume{Name: name, VolumeSource: corev1.VolumeSource{
		PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: claim},
	}}
}

func TestSetupSplitConfigVolume(t *testing.T) {
	t.Parallel()
	defaults := configVolumeInput{app: "radarr", namespace: "preview-pr-7", pr: "7", claim: "radarr-config", domain: "example.test"}
	firstRun := configVolumeScenario("configvolume_first_run", defaults)
	rerun := configVolumeScenario("configvolume_rerun", defaults)
	rerun.betweenRuns = func(*testing.T, client.Client) {}
	custom := configVolumeScenario("configvolume_custom_names", configVolumeInput{
		app: "sonarr", namespace: "sandbox-review", pr: "42", claim: "tv-settings",
		domain: "apps.example.org", snapshotClass: "csi-custom-snapclass", restoreSize: "7Gi",
	})

	testSplitScenario(t, firstRun, func(t *testing.T, outcome splitOutcome) {
		if got := outcome.recorder.counts["Update"]; got != 1 {
			t.Errorf("first run Updates = %d, want the Deployment update only", got)
		}
		if !strings.Contains(outcome.recorder.trace.String(), "call Update Deployment preview-pr-7/radarr") {
			t.Error("first run did not reach the Deployment update")
		}
	})
	testSplitScenario(t, rerun, nil)
	t.Run(custom.name, func(t *testing.T) {
		t.Parallel()
		pinSplitScenario(t, custom, nil)
	})
}

func s3ProxyScenario(name, namespace, bucket, pr string) splitScenario {
	return splitScenario{
		name:   name,
		domain: "example.test",
		run: func(ctx context.Context, h *PreviewHandler) error {
			return h.setupS3Proxy(ctx, namespace, bucket, pr)
		},
	}
}

func TestSetupSplitS3Proxy(t *testing.T) {
	t.Parallel()
	testSplitScenario(t, s3ProxyScenario("s3proxy_first_run", "preview-pr-7", "media-bucket", "7"), nil)
	custom := s3ProxyScenario("s3proxy_custom_names", "sandbox-review", "tv-bucket", "42")
	t.Run(custom.name, func(t *testing.T) {
		t.Parallel()
		pinSplitScenario(t, custom, nil)
	})

	claimKey := types.NamespacedName{Namespace: "preview-pr-7", Name: "s3proxy-data"}
	rerun := s3ProxyScenario("s3proxy_rerun", "preview-pr-7", "media-bucket", "7")
	rerun.betweenRuns = func(t *testing.T, c client.Client) {
		t.Helper()
		var claim corev1.PersistentVolumeClaim
		if err := c.Get(t.Context(), claimKey, &claim); err != nil {
			t.Fatal(err)
		}
		claim.Spec.VolumeName = "pv-bound-0001"
		if err := c.Update(t.Context(), &claim); err != nil {
			t.Fatal(err)
		}
	}
	testSplitScenario(t, rerun, func(t *testing.T, outcome splitOutcome) {
		if strings.Contains(outcome.recorder.trace.String(), "call Update PersistentVolumeClaim") {
			t.Error("the bound claim received an Update")
		}
		var stored corev1.PersistentVolumeClaim
		if err := outcome.stored.Get(t.Context(), claimKey, &stored); err != nil {
			t.Fatal(err)
		}
		// What the unrecorded run created (resourceVersion 1) plus the one edit above (2).
		if stored.Spec.VolumeName != "pv-bound-0001" || stored.ResourceVersion != "2" {
			t.Errorf("claim changed: volumeName %q resourceVersion %q", stored.Spec.VolumeName, stored.ResourceVersion)
		}
		if !reflect.DeepEqual(stored.Spec.AccessModes, []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}) {
			t.Errorf("claim access modes = %v", stored.Spec.AccessModes)
		}
	})
}

package controller

import (
	"context"
	"testing"
	"time"

	kustomizev1 "github.com/fluxcd/kustomize-controller/api/v1"
	"github.com/fluxcd/pkg/apis/kustomize"
	"github.com/go-logr/logr"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "github.com/fredericrous/homelab-preview-operator/api/v1"
)

// Characterization of KustomizationReconciler.Reconcile's state machine: the
// requeue each state returns and the annotations and suspend flag it leaves.

func runKustomizationReconcile(t *testing.T, ks *kustomizev1.Kustomization) (*kustomizev1.Kustomization, ctrl.Result, error) {
	t.Helper()
	scheme := forgeScheme(t)
	if err := v1.AddToScheme(scheme); err != nil {
		t.Fatalf("adding preview API to scheme: %v", err)
	}
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(ks).Build()
	reconciler := &KustomizationReconciler{Client: fakeClient, Log: logr.Discard(), Scheme: scheme, PreviewDomain: "example.test"}
	key := types.NamespacedName{Namespace: ks.Namespace, Name: ks.Name}
	res, err := reconciler.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	var got kustomizev1.Kustomization
	if gerr := fakeClient.Get(context.Background(), key, &got); gerr != nil {
		if !apierrors.IsNotFound(gerr) {
			t.Fatalf("reading back the Kustomization: %v", gerr)
		}
		return nil, res, err // gone: only teardown may remove it
	}
	return &got, res, err
}

func requireFound(t *testing.T, got *kustomizev1.Kustomization) {
	t.Helper()
	if got == nil {
		t.Fatal("the Kustomization was deleted")
	}
}

func reconcileTestKS(annotations map[string]string) *kustomizev1.Kustomization {
	ks := &kustomizev1.Kustomization{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "app",
			Namespace:   "preview-pr-7",
			Labels:      map[string]string{PreviewEnvironmentLabel: "true", AppNameLabel: "demo"},
			Annotations: annotations,
		},
	}
	return ks
}

func reconcileTestHash() string { return hashPreviewConfigSpec(&v1.PreviewConfig{}) }

func TestKustomizationReconcileAddsFinalizerAndRequeues(t *testing.T) {
	got, res, err := runKustomizationReconcile(t, reconcileTestKS(nil))
	requireFound(t, got)
	if err != nil || !res.Requeue {
		t.Fatalf("want Requeue without error, got %+v, %v", res, err)
	}
	if !controllerutil.ContainsFinalizer(got, PreviewFinalizer) {
		t.Error("finalizer not added")
	}
}

func TestKustomizationReconcileIgnoresNonPreview(t *testing.T) {
	ks := reconcileTestKS(nil)
	ks.Labels = nil
	got, res, err := runKustomizationReconcile(t, ks)
	requireFound(t, got)
	if err != nil || res != (ctrl.Result{}) {
		t.Fatalf("want empty result, got %+v, %v", res, err)
	}
	if controllerutil.ContainsFinalizer(got, PreviewFinalizer) {
		t.Error("a non-preview Kustomization got a finalizer")
	}
}

func TestKustomizationReconcilePreviewConfigChangedResuspends(t *testing.T) {
	ks := reconcileTestKS(map[string]string{
		PatchesAppliedAnnotation:     "true",
		CredentialsPatchedAnnotation: "true",
		InfraCreatedAnnotation:       "true",
		ConfigHashAnnotation:         "stale",
	})
	ks.Spec.Patches = []kustomize.Patch{{Patch: "- op: add"}}
	controllerutil.AddFinalizer(ks, PreviewFinalizer)
	got, res, err := runKustomizationReconcile(t, ks)
	requireFound(t, got)
	if err != nil || res.RequeueAfter != 5*time.Second {
		t.Fatalf("want 5s requeue, got %+v, %v", res, err)
	}
	if !got.Spec.Suspend {
		t.Error("Kustomization not suspended")
	}
	annotations := got.GetAnnotations()
	if _, ok := annotations[PatchesAppliedAnnotation]; ok {
		t.Error("patches-applied annotation kept")
	}
	if _, ok := annotations[CredentialsPatchedAnnotation]; ok {
		t.Error("credentials-patched annotation kept")
	}
	if annotations[InfraCreatedAnnotation] != "true" {
		t.Error("infra-created must be kept so nothing re-clones")
	}
}

func TestKustomizationReconcileClearedPatchesResuspends(t *testing.T) {
	ks := reconcileTestKS(map[string]string{
		PatchesAppliedAnnotation:     "true",
		CredentialsPatchedAnnotation: "true",
		InfraCreatedAnnotation:       "true",
		ConfigHashAnnotation:         reconcileTestHash(),
	})
	controllerutil.AddFinalizer(ks, PreviewFinalizer)
	got, res, err := runKustomizationReconcile(t, ks)
	requireFound(t, got)
	if err != nil || res.RequeueAfter != 5*time.Second {
		t.Fatalf("want 5s requeue, got %+v, %v", res, err)
	}
	if !got.Spec.Suspend {
		t.Error("Kustomization not suspended")
	}
	if _, ok := got.GetAnnotations()[PatchesAppliedAnnotation]; ok {
		t.Error("patches-applied annotation kept")
	}
}

func TestKustomizationReconcileSettledIsQuiet(t *testing.T) {
	ks := reconcileTestKS(map[string]string{
		PatchesAppliedAnnotation:     "true",
		CredentialsPatchedAnnotation: "true",
		InfraCreatedAnnotation:       "true",
		ConfigHashAnnotation:         reconcileTestHash(),
	})
	ks.Spec.Patches = []kustomize.Patch{{Patch: "- op: add"}}
	controllerutil.AddFinalizer(ks, PreviewFinalizer)
	got, res, err := runKustomizationReconcile(t, ks)
	requireFound(t, got)
	if err != nil || res != (ctrl.Result{}) {
		t.Fatalf("want empty result, got %+v, %v", res, err)
	}
	if got.Spec.Suspend {
		t.Error("a settled Kustomization was suspended")
	}
}

func TestKustomizationReconcileDeletionDropsFinalizer(t *testing.T) {
	ks := reconcileTestKS(nil)
	now := metav1.Now()
	ks.DeletionTimestamp = &now
	controllerutil.AddFinalizer(ks, PreviewFinalizer)
	got, res, err := runKustomizationReconcile(t, ks)
	if err != nil || res != (ctrl.Result{}) {
		t.Fatalf("want empty result, got %+v, %v", res, err)
	}
	if got != nil && controllerutil.ContainsFinalizer(got, PreviewFinalizer) {
		t.Error("finalizer kept after teardown")
	}
}

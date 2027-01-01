package controller

import (
	"context"
	stderrors "errors"
	"testing"

	logr "github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	kustomizev1 "github.com/fluxcd/kustomize-controller/api/v1"

	v1 "github.com/fredericrous/homelab-preview-operator/api/v1"
)

func TestHashPreviewConfigSpec(t *testing.T) {
	if hashPreviewConfigSpec(nil) != "" {
		t.Error("nil config should hash to empty string")
	}
	a := &v1.PreviewConfig{Spec: v1.PreviewConfigSpec{
		DeploymentType:  v1.DeploymentTypeDeployment,
		DeploymentPatch: &v1.DeploymentPatch{RemoveContainers: []string{"litestream"}},
	}}
	b := &v1.PreviewConfig{Spec: v1.PreviewConfigSpec{
		DeploymentType:  v1.DeploymentTypeDeployment,
		DeploymentPatch: &v1.DeploymentPatch{RemoveContainers: []string{"litestream", "s3-prune"}},
	}}
	if hashPreviewConfigSpec(a) == "" {
		t.Fatal("expected a non-empty hash")
	}
	// Two separate calls, held in variables: comparing the calls inline reads
	// as a tautology to the compiler and to staticcheck (SA4000), even though
	// the point is that repeated hashing of the same spec agrees.
	first := hashPreviewConfigSpec(a)
	second := hashPreviewConfigSpec(a)
	if first != second {
		t.Error("hash must be deterministic")
	}
	if hashPreviewConfigSpec(a) == hashPreviewConfigSpec(b) {
		t.Error("a spec change (added removeContainers) must change the hash")
	}
}

func snapScheme() *runtime.Scheme {
	s := runtime.NewScheme()
	_ = corev1.AddToScheme(s)
	for _, k := range []string{"VolumeSnapshot", "VolumeSnapshotContent"} {
		s.AddKnownTypeWithName(schema.GroupVersionKind{Group: "snapshot.storage.k8s.io", Version: "v1", Kind: k}, &unstructured.Unstructured{})
		s.AddKnownTypeWithName(schema.GroupVersionKind{Group: "snapshot.storage.k8s.io", Version: "v1", Kind: k + "List"}, &unstructured.UnstructuredList{})
	}
	return s
}

func snapObj(kind, ns, name string) *unstructured.Unstructured {
	o := &unstructured.Unstructured{}
	o.SetGroupVersionKind(schema.GroupVersionKind{Group: "snapshot.storage.k8s.io", Version: "v1", Kind: kind})
	if ns != "" {
		o.SetNamespace(ns)
	}
	o.SetName(name)
	return o
}

func TestTeardownSnapshots(t *testing.T) {
	// App namespace carries the CNPG annotation so the CNPG snapshot in the
	// cluster namespace is also reaped.
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: "myapp",
			Annotations: map[string]string{
				"postgres.cnpg.io/cluster-name":      "postgres-apps",
				"postgres.cnpg.io/cluster-namespace": "postgres",
			},
		},
	}
	objs := []*unstructured.Unstructured{
		snapObj("VolumeSnapshotContent", "", "config-preview-myapp-pr-7-content"),
		snapObj("VolumeSnapshotContent", "", "postgres-preview-7-content"),
		snapObj("VolumeSnapshot", "myapp", "config-preview-pr-7"),
		snapObj("VolumeSnapshot", "postgres", "postgres-preview-pr-7"),
	}
	b := fake.NewClientBuilder().WithScheme(snapScheme()).WithObjects(ns)
	for _, o := range objs {
		b = b.WithObjects(o)
	}
	c := b.Build()
	h := &PreviewHandler{client: c, log: logr.Discard()}

	if err := h.TeardownSnapshots(context.Background(), "myapp", "7"); err != nil {
		t.Fatalf("teardown: %v", err)
	}
	for _, o := range objs {
		got := o.DeepCopy()
		err := c.Get(context.Background(), types.NamespacedName{Namespace: o.GetNamespace(), Name: o.GetName()}, got)
		if !errors.IsNotFound(err) {
			t.Errorf("%s %s/%s should be deleted, got err=%v", o.GetKind(), o.GetNamespace(), o.GetName(), err)
		}
	}
	// Idempotent: a second teardown with everything already gone must not error.
	if err := h.TeardownSnapshots(context.Background(), "myapp", "7"); err != nil {
		t.Errorf("second teardown should be a no-op, got %v", err)
	}
}

func TestTeardownSnapshotsNamespaceNotFound(t *testing.T) {
	configSnapshot := snapObj("VolumeSnapshot", "myapp", "config-preview-pr-7")
	c := fake.NewClientBuilder().WithScheme(snapScheme()).WithObjects(configSnapshot).Build()
	h := &PreviewHandler{client: c, log: logr.Discard()}

	if err := h.TeardownSnapshots(context.Background(), "myapp", "7"); err != nil {
		t.Fatalf("a missing namespace must still tear down, got %v", err)
	}
	got := configSnapshot.DeepCopy()
	if err := c.Get(context.Background(), types.NamespacedName{Namespace: "myapp", Name: "config-preview-pr-7"}, got); !errors.IsNotFound(err) {
		t.Errorf("config snapshot should be deleted, got err=%v", err)
	}
}

func TestTeardownSnapshotsNamespaceGoneDeletesLabelledCNPGSnapshot(t *testing.T) {
	pg := snapObj("VolumeSnapshot", "db", "postgres-preview-pr-7")
	pg.SetLabels(map[string]string{"preview.homelab/pr": "7", "preview.homelab/type": "database"})
	other := snapObj("VolumeSnapshot", "db", "postgres-preview-pr-8")
	other.SetLabels(map[string]string{"preview.homelab/pr": "8", "preview.homelab/type": "database"})
	unlabelled := snapObj("VolumeSnapshot", "other", "postgres-preview-pr-7")
	restore := snapObj("VolumeSnapshot", "preview-pr-7-myapp", "postgres-preview-snapshot")
	restore.SetLabels(map[string]string{"preview.homelab/pr": "7", "preview.homelab/type": "database"})
	c := fake.NewClientBuilder().WithScheme(snapScheme()).WithObjects(pg, other, unlabelled, restore).Build()
	h := &PreviewHandler{client: c, log: logr.Discard()}

	if err := h.TeardownSnapshots(context.Background(), "myapp", "7"); err != nil {
		t.Fatalf("teardown: %v", err)
	}
	get := func(o *unstructured.Unstructured) error {
		return c.Get(context.Background(), types.NamespacedName{Namespace: o.GetNamespace(), Name: o.GetName()}, o.DeepCopy())
	}
	if err := get(pg); !errors.IsNotFound(err) {
		t.Errorf("labelled CNPG snapshot should be deleted, got %v", err)
	}
	if err := get(other); err != nil {
		t.Errorf("another PR's snapshot must stay, got %v", err)
	}
	if err := get(unlabelled); err != nil {
		t.Errorf("an unlabelled snapshot must stay, got %v", err)
	}
	if err := get(restore); err != nil {
		t.Errorf("the labelled restore snapshot under another name must stay, got %v", err)
	}
}

func TestTeardownSnapshotsNamespaceGoneListErrorIsReturned(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(snapScheme()).
		WithInterceptorFuncs(interceptor.Funcs{
			List: func(ctx context.Context, cl client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
				return stderrors.New("etcd timeout")
			},
		}).Build()
	h := &PreviewHandler{client: c, log: logr.Discard()}
	if err := h.TeardownSnapshots(context.Background(), "myapp", "7"); err == nil {
		t.Fatal("a list error must be returned so the finalizer stays")
	}
}

func TestTeardownSnapshotsNamespaceReadError(t *testing.T) {
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name:        "myapp",
		Annotations: map[string]string{"postgres.cnpg.io/cluster-name": "postgres-apps"},
	}}
	pg := snapObj("VolumeSnapshot", "postgres", "postgres-preview-pr-7")
	c := fake.NewClientBuilder().WithScheme(snapScheme()).WithObjects(ns, pg).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, cl client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				if _, ok := obj.(*corev1.Namespace); ok {
					return stderrors.New("etcd timeout")
				}
				return cl.Get(ctx, key, obj, opts...)
			},
		}).Build()
	h := &PreviewHandler{client: c, log: logr.Discard()}

	if err := h.TeardownSnapshots(context.Background(), "myapp", "7"); err == nil {
		t.Fatal("a transient namespace read error must be returned so the finalizer stays")
	}
	// The CNPG snapshot is still there: a retry will reap it.
	if err := c.Get(context.Background(), types.NamespacedName{Namespace: "postgres", Name: "postgres-preview-pr-7"}, pg.DeepCopy()); err != nil {
		t.Errorf("cnpg snapshot should remain for the retry, got %v", err)
	}
}

// A transient namespace read error keeps the finalizer, so the deletion is retried.
func TestReconcileDeletionKeepsFinalizerOnNamespaceReadError(t *testing.T) {
	scheme := snapScheme()
	if err := kustomizev1.AddToScheme(scheme); err != nil {
		t.Fatalf("adding kustomizev1 to scheme: %v", err)
	}
	ks := &kustomizev1.Kustomization{ObjectMeta: metav1.ObjectMeta{
		Name: "myapp", Namespace: "preview-pr-7", Finalizers: []string{PreviewFinalizer},
	}}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(ks).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, cl client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				if _, ok := obj.(*corev1.Namespace); ok {
					return stderrors.New("etcd timeout")
				}
				return cl.Get(ctx, key, obj, opts...)
			},
		}).Build()
	r := &KustomizationReconciler{Client: c}
	h := &PreviewHandler{client: c, log: logr.Discard()}

	if _, err := r.reconcileDeletion(context.Background(), ks, h, "myapp", logr.Discard()); err == nil {
		t.Fatal("reconcileDeletion must return the namespace read error")
	}
	if !controllerutil.ContainsFinalizer(ks, PreviewFinalizer) {
		t.Error("the finalizer must stay while the namespace cannot be read")
	}
}

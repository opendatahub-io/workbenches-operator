/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"testing"

	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	componentsv1alpha1 "github.com/opendatahub-io/workbenches-operator/api/v1alpha1"
	"github.com/opendatahub-io/workbenches-operator/internal/gvk"
	"github.com/opendatahub-io/workbenches-operator/internal/metadata"
)

func TestApplyImageStreamVisibility(t *testing.T) {
	g := NewWithT(t)
	testEnv := &envtest.Environment{
		CRDDirectoryPaths:     []string{"testdata/imagestream-crd.yaml"},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := testEnv.Start()
	g.Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { g.Expect(testEnv.Stop()).To(Succeed()) })
	k8sClient, err := client.NewWithWatch(cfg, client.Options{})
	g.Expect(err).NotTo(HaveOccurred())

	const hidden = metadata.NotebookImageHiddenAnnotation

	type fixture struct {
		desired    *unstructured.Unstructured
		reconciler *WorkbenchesReconciler
		getLive    func() *unstructured.Unstructured
		apply      func()
		toggle     func(string)
	}
	setup := func(t *testing.T) fixture {
		t.Helper()
		g := NewWithT(t)
		ctx := t.Context()
		desired := &unstructured.Unstructured{}
		desired.SetGroupVersionKind(gvk.ImageStream)
		desired.SetName("visibility-test")
		desired.SetNamespace("default")
		desired.SetAnnotations(map[string]string{hidden: "true"})
		g.Expect(unstructured.SetNestedField(desired.Object, true, "spec", "lookupPolicy", "local")).To(Succeed())
		reconciler := &WorkbenchesReconciler{Client: k8sClient}
		t.Cleanup(func() {
			g.Expect(client.IgnoreNotFound(k8sClient.Delete(context.Background(), desired))).To(Succeed())
		})

		getLive := func() *unstructured.Unstructured {
			live := &unstructured.Unstructured{}
			live.SetGroupVersionKind(gvk.ImageStream)
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(desired), live)).To(Succeed())
			return live
		}

		apply := func() {
			// Rendered objects start fresh on each reconcile. ImageStreams do not get
			// owner references, so no Workbenches CR is needed in this test.
			g.Expect(reconciler.applyObjects(ctx, &componentsv1alpha1.Workbenches{}, []*unstructured.Unstructured{desired.DeepCopy()})).To(Succeed())
		}

		toggle := func(value string) {
			// Match the dashboard: an RFC 6902 add replaces the annotation if present.
			live := getLive()
			patch := `[{"op":"add","path":"/metadata/annotations/opendatahub.io~1notebook-image-hidden","value":"` + value + `"}]`
			g.Expect(k8sClient.Patch(ctx, live, client.RawPatch(types.JSONPatchType, []byte(patch)), client.FieldOwner("dashboard"))).To(Succeed())
		}

		return fixture{desired: desired, reconciler: reconciler, getLive: getLive, apply: apply, toggle: toggle}
	}

	t.Run("seeds the default and preserves toggles while updating and pruning manifest fields", func(t *testing.T) {
		g := NewWithT(t)
		f := setup(t)
		f.apply()
		g.Expect(f.getLive().GetAnnotations()).To(HaveKeyWithValue(hidden, "true"))
		live := f.getLive()
		g.Expect(live.GetLabels()).To(HaveKeyWithValue(metadata.PartOfLabelKey, metadata.ComponentLabelValue))
		f.apply()
		g.Expect(f.getLive().GetResourceVersion()).To(Equal(live.GetResourceVersion()), "an unchanged apply must not requeue the controller")

		f.toggle("false")
		g.Expect(unstructured.SetNestedField(f.desired.Object, false, "spec", "lookupPolicy", "local")).To(Succeed())
		f.apply()
		live = f.getLive()
		g.Expect(live.GetAnnotations()).To(HaveKeyWithValue(hidden, "false"))
		local, found, err := unstructured.NestedBool(live.Object, "spec", "lookupPolicy", "local")
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(found).To(BeTrue())
		g.Expect(local).To(BeFalse())

		f.toggle("true")
		f.desired.SetAnnotations(nil) // a newly rendered manifest defaults to visible
		unstructured.RemoveNestedField(f.desired.Object, "spec")
		f.apply()
		live = f.getLive()
		g.Expect(live.GetAnnotations()).To(HaveKeyWithValue(hidden, "true"))
		_, found, err = unstructured.NestedBool(live.Object, "spec", "lookupPolicy", "local")
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(found).To(BeFalse(), "the create step must not acquire ownership of spec")
	})

	t.Run("preserves both a prior SSA-owned default and an administrator removing it", func(t *testing.T) {
		g := NewWithT(t)
		f := setup(t)
		// Reproduce initial creation by the previous operator version.
		g.Expect(f.reconciler.applyManifest(t.Context(), f.desired.DeepCopy())).To(Succeed())
		f.apply()
		g.Expect(f.getLive().GetAnnotations()).To(HaveKeyWithValue(hidden, "true"))

		live := f.getLive()
		patch := `[{"op":"remove","path":"/metadata/annotations/opendatahub.io~1notebook-image-hidden"}]`
		g.Expect(k8sClient.Patch(t.Context(), live, client.RawPatch(types.JSONPatchType, []byte(patch)))).To(Succeed())
		f.apply()
		g.Expect(f.getLive().GetAnnotations()).NotTo(HaveKey(hidden))
	})

	t.Run("retries a stale apply without overwriting a concurrent toggle", func(t *testing.T) {
		g := NewWithT(t)
		f := setup(t)
		f.apply()
		conflicted := false
		f.reconciler.Client = interceptor.NewClient(k8sClient, interceptor.Funcs{
			Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
				if !conflicted {
					f.toggle("false")
					err := c.Patch(ctx, obj, patch, opts...)
					g.Expect(apierrors.IsConflict(err)).To(BeTrue(), "expected a stale resourceVersion conflict, got %v", err)
					conflicted = true
					return err
				}
				return c.Patch(ctx, obj, patch, opts...)
			},
		})
		f.apply()
		g.Expect(conflicted).To(BeTrue())
		g.Expect(f.getLive().GetAnnotations()).To(HaveKeyWithValue(hidden, "false"))
	})

	t.Run("preserves visibility if another writer creates the stream after the lookup", func(t *testing.T) {
		g := NewWithT(t)
		f := setup(t)
		f.reconciler.Client = interceptor.NewClient(k8sClient, interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				concurrent := f.desired.DeepCopy()
				concurrent.SetAnnotations(map[string]string{hidden: "false"})
				g.Expect(c.Create(ctx, concurrent)).To(Succeed())
				return c.Create(ctx, obj, opts...)
			},
		})
		f.apply()
		g.Expect(f.getLive().GetAnnotations()).To(HaveKeyWithValue(hidden, "false"))
	})
}

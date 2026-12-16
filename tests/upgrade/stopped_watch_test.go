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

package upgrade

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"

	"github.com/opendatahub-io/workbenches-operator/internal/gvk"
)

// TestStoppedNotebookWatch runs in a separate process so it can observe the
// stopped Notebook while the shell applies the CRD and rolls the operator.
func TestStoppedNotebookWatch(t *testing.T) {
	if os.Getenv("UPGRADE_WATCH_STOPPED") != "1" {
		t.Skip("UPGRADE_WATCH_STOPPED is unset; run tests/upgrade/run.sh")
	}

	config, err := upgradeRESTConfig()
	if err != nil {
		t.Fatal(err)
	}
	apiClient, err := dynamic.NewForConfig(config)
	if err != nil {
		t.Fatal(err)
	}

	finished := make(chan os.Signal, 1)
	signal.Notify(finished, syscall.SIGTERM)
	defer signal.Stop(finished)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// Bound startup without putting a deadline on the established streams.
	startupTimer := time.AfterFunc(25*time.Second, cancel)
	defer startupTimer.Stop()

	ns := envOr("WORKLOAD_NAMESPACE", "upgrade-workbenches")
	watches := stoppedNotebookWatches(ns)
	for i := range watches {
		w := &watches[i]
		if err := w.start(ctx, apiClient); err != nil {
			t.Fatalf("start stopped Notebook watch for %s: %v", w.resource.Resource, err)
		}
		defer w.stream.Stop()
	}

	if !startupTimer.Stop() {
		t.Fatal("timed out starting stopped Notebook watches")
	}
	t.Log("stopped Notebook watches are ready")
	if err := monitorStoppedNotebook(watches, finished); err != nil {
		t.Fatal(err)
	}
}

type stoppedResourceWatch struct {
	resource  schema.GroupVersionResource
	namespace string
	options   metav1.ListOptions
	check     func(*unstructured.Unstructured) error
	stream    watch.Interface
}

func stoppedNotebookWatches(namespace string) [3]stoppedResourceWatch {
	byName := metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector("metadata.name", stoppedNotebookName).String()}

	return [3]stoppedResourceWatch{
		{
			resource:  gvk.Notebook.GroupVersion().WithResource("notebooks"),
			namespace: namespace,
			options:   byName,
			check:     checkStoppedAnnotation,
		},
		{
			resource:  schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "statefulsets"},
			namespace: namespace,
			options:   byName,
			check:     checkStoppedReplicas,
		},
		{
			resource:  schema.GroupVersionResource{Version: "v1", Resource: "pods"},
			namespace: namespace,
			options:   metav1.ListOptions{LabelSelector: labels.Set{notebookNameLabel: stoppedNotebookName}.String()},
			check:     unexpectedStoppedPod,
		},
	}
}

func (w *stoppedResourceWatch) start(ctx context.Context, apiClient dynamic.Interface) error {
	resource := apiClient.Resource(w.resource).Namespace(w.namespace)
	list, err := resource.List(ctx, w.options)
	if err != nil {
		return fmt.Errorf("list initial state: %w", err)
	}
	if len(list.Items) == 0 && w.resource.Resource != "pods" {
		return fmt.Errorf("%s/%s is missing", w.namespace, stoppedNotebookName)
	}
	for i := range list.Items {
		if checkErr := w.check(&list.Items[i]); checkErr != nil {
			return checkErr
		}
	}

	// Watch from the version we validated, so changes between List and Watch
	// are replayed instead of falling into another sampling gap.
	options := w.options
	options.ResourceVersion = list.GetResourceVersion()
	if options.ResourceVersion == "" {
		return errors.New("initial list has no resource version")
	}
	w.stream, err = resource.Watch(ctx, options)
	if err != nil {
		return fmt.Errorf("watch from resource version %s: %w", options.ResourceVersion, err)
	}

	return nil
}

func monitorStoppedNotebook(watches [3]stoppedResourceWatch, finished <-chan os.Signal) error {
	notebooks := watches[0].stream.ResultChan()
	sets := watches[1].stream.ResultChan()
	pods := watches[2].stream.ResultChan()
	for {
		var err error
		select {
		case event, ok := <-notebooks:
			err = watches[0].checkEvent(event, ok)
		case event, ok := <-sets:
			err = watches[1].checkEvent(event, ok)
		case event, ok := <-pods:
			err = watches[2].checkEvent(event, ok)
		case <-finished:
			return drainStoppedWatches(watches)
		}
		if err != nil {
			return err
		}
	}
}

func drainStoppedWatches(watches [3]stoppedResourceWatch) error {
	for i := range watches {
		w := &watches[i]
		for draining := true; draining; {
			select {
			case event, ok := <-w.stream.ResultChan():
				if err := w.checkEvent(event, ok); err != nil {
					return err
				}
			default:
				draining = false
			}
		}
	}

	return nil
}

func (w *stoppedResourceWatch) checkEvent(event watch.Event, ok bool) error {
	if !ok {
		return fmt.Errorf("lost %s watch continuity in %s: stream closed", w.resource.Resource, w.namespace)
	}
	if event.Type == watch.Error {
		return fmt.Errorf("lost %s watch continuity in %s: %w", w.resource.Resource, w.namespace, apierrors.FromObject(event.Object))
	}
	if event.Type == watch.Bookmark {
		return nil
	}
	obj, ok := event.Object.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("unexpected object %T on %s watch", event.Object, w.resource.Resource)
	}
	if event.Type == watch.Deleted && w.resource.Resource != "pods" {
		return fmt.Errorf("%s %s/%s was deleted while stopped", w.resource.Resource, obj.GetNamespace(), obj.GetName())
	}

	return w.check(obj)
}

func checkStoppedAnnotation(obj *unstructured.Unstructured) error {
	if actual := obj.GetAnnotations()[stoppedAnnotationKey]; actual != stoppedAnnotation {
		return fmt.Errorf("Notebook %s/%s lost its stop request: %s=%q, want %q",
			obj.GetNamespace(), obj.GetName(), stoppedAnnotationKey, actual, stoppedAnnotation)
	}

	return nil
}

func checkStoppedReplicas(obj *unstructured.Unstructured) error {
	replicas, found, err := unstructured.NestedInt64(obj.Object, "spec", "replicas")
	if err != nil {
		return fmt.Errorf("read StatefulSet %s/%s replicas: %w", obj.GetNamespace(), obj.GetName(), err)
	}
	if !found || replicas != 0 {
		return fmt.Errorf("StatefulSet %s/%s is not scaled to zero (replicas=%d, found=%t)",
			obj.GetNamespace(), obj.GetName(), replicas, found)
	}

	return nil
}

func unexpectedStoppedPod(obj *unstructured.Unstructured) error {
	return fmt.Errorf("stopped Notebook had a pod during the upgrade: %s/%s", obj.GetNamespace(), obj.GetName())
}

func TestStoppedNotebookMonitor(t *testing.T) {
	for _, tt := range []struct {
		name string
		send func([3]*watch.RaceFreeFakeWatcher)
		want string
	}{
		{name: "unchanged", send: func([3]*watch.RaceFreeFakeWatcher) {}},
		{
			name: "lost stop annotation",
			send: func(streams [3]*watch.RaceFreeFakeWatcher) {
				streams[0].Modify(&unstructured.Unstructured{})
			},
			want: "lost its stop request",
		},
		{
			name: "scaled up",
			send: func(streams [3]*watch.RaceFreeFakeWatcher) {
				streams[1].Modify(&unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"replicas": int64(1)}}})
			},
			want: "not scaled to zero",
		},
		{
			name: "transient pod",
			send: func(streams [3]*watch.RaceFreeFakeWatcher) {
				pod := &unstructured.Unstructured{}
				streams[2].Add(pod)
				streams[2].Delete(pod)
			},
			want: "had a pod during the upgrade",
		},
		{
			name: "closed stream",
			send: func(streams [3]*watch.RaceFreeFakeWatcher) {
				streams[2].Stop()
			},
			want: "lost pods watch continuity",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			watches := stoppedNotebookWatches("upgrade-workbenches")
			var streams [3]*watch.RaceFreeFakeWatcher
			for i := range watches {
				streams[i] = watch.NewRaceFreeFake()
				watches[i].stream = streams[i]
				defer streams[i].Stop()
			}
			tt.send(streams)
			finished := make(chan os.Signal, 1)
			finished <- syscall.SIGTERM

			err := monitorStoppedNotebook(watches, finished)
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}

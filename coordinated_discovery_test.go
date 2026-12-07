package l2lib

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/redhat-cne/l2discovery-lib/exports"
	"github.com/redhat-cne/l2discovery-lib/pkg/l2client"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func TestWaitForRoundMarkerRequiresEveryPod(t *testing.T) {
	for _, allReady := range []bool{false, true} {
		t.Run(fmt.Sprintf("allReady=%t", allReady), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if allReady || strings.HasSuffix(r.URL.Path, "/first/log") {
					fmt.Fprintln(w, exports.DiscoveryReceiversReady)
				}
			}))
			defer server.Close()
			client, err := kubernetes.NewForConfig(&rest.Config{Host: server.URL})
			if err != nil {
				t.Fatal(err)
			}
			original := l2client.Client
			l2client.Client.K8sClient = client
			t.Cleanup(func() { l2client.Client = original })

			config := L2DiscoveryConfig{L2DiscoveryPods: map[string]*corev1.Pod{
				"first":  {ObjectMeta: metav1.ObjectMeta{Name: "first", Namespace: L2DiscoveryNsName}, Spec: corev1.PodSpec{NodeName: "first"}},
				"second": {ObjectMeta: metav1.ObjectMeta{Name: "second", Namespace: L2DiscoveryNsName}, Spec: corev1.PodSpec{NodeName: "second"}},
			}}
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()
			err = config.waitForRoundMarker(ctx, exports.DiscoveryReceiversReady+"\n")
			if allReady && err != nil {
				t.Fatal(err)
			}
			if !allReady && (!errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "second")) {
				t.Fatalf("expected deadline on the second pod, got %v", err)
			}
		})
	}
}

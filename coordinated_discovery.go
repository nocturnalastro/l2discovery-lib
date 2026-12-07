package l2lib

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redhat-cne/l2discovery-lib/exports"
	"github.com/redhat-cne/l2discovery-lib/pkg/l2client"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

func (config *L2DiscoveryConfig) runCoordinatedRound() error {
	ctx, cancel := context.WithTimeout(context.Background(), timeoutDaemon)
	defer cancel()
	if len(config.L2DiscoveryPods) == 0 {
		return fmt.Errorf("no pods available for coordinated discovery")
	}
	if err := config.waitForRoundMarker(ctx, exports.DiscoveryReceiversReady+"\n"); err != nil {
		return err
	}
	if err := config.signalDiscoveryPods(ctx, exports.DiscoveryStartFile); err != nil {
		return err
	}
	if err := config.waitForRoundMarker(ctx, exports.DiscoveryProbesSent+"\n"); err != nil {
		return err
	}
	// Let bound receivers process the tail of the probe burst before snapshotting.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Second):
	}
	if err := config.signalDiscoveryPods(ctx, exports.DiscoveryReportFile); err != nil {
		return err
	}
	return config.waitForRoundMarker(ctx, exports.DiscoveryReportMarker)
}

func (config *L2DiscoveryConfig) waitForRoundMarker(ctx context.Context, marker string) error {
	for _, pod := range config.L2DiscoveryPods {
		err := wait.PollUntilContextCancel(ctx, time.Second, true, func(ctx context.Context) (bool, error) {
			data, err := l2client.Client.K8sClient.CoreV1().Pods(pod.Namespace).GetLogs(pod.Name,
				&corev1.PodLogOptions{Container: L2DiscoveryContainerName}).DoRaw(ctx)
			if err != nil {
				return false, err
			}
			return strings.Contains(string(data), marker), nil
		})
		if err != nil {
			return fmt.Errorf("waiting for %s on %s: %w", strings.TrimSpace(marker), pod.Spec.NodeName, err)
		}
	}
	return nil
}

func (config *L2DiscoveryConfig) signalDiscoveryPods(ctx context.Context, path string) error {
	if l2client.Client.Rest == nil {
		return fmt.Errorf("coordinated discovery requires a Kubernetes REST configuration")
	}
	for _, pod := range config.L2DiscoveryPods {
		req := l2client.Client.K8sClient.CoreV1().RESTClient().Post().Resource("pods").
			Namespace(pod.Namespace).Name(pod.Name).SubResource("exec").
			VersionedParams(&corev1.PodExecOptions{
				Container: L2DiscoveryContainerName,
				Command:   []string{"/usr/bin/touch", path},
			}, scheme.ParameterCodec)
		executor, err := remotecommand.NewSPDYExecutor(l2client.Client.Rest, "POST", req.URL())
		if err == nil {
			err = executor.StreamWithContext(ctx, remotecommand.StreamOptions{})
		}
		if err != nil {
			return fmt.Errorf("signalling %s on %s: %w", path, pod.Spec.NodeName, err)
		}
	}
	return nil
}

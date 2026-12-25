package kube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
	utilexec "k8s.io/client-go/util/exec"
	"k8s.io/streaming/pkg/httpstream"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	defaultShell      = "command -v bash >/dev/null && exec bash || exec sh"
	debugStartTimeout = 2 * time.Minute
)

// PodShell works like kubectl exec -it, or like kubectl debug -it if DebugImage is set.
func (r *Reader) PodShell(ctx context.Context, clusterID string, kubeconfig []byte, shell domain.ShellRequest, tty ports.TerminalIO) error {
	c, err := r.client(clusterID, kubeconfig)
	if err != nil {
		return err
	}
	request := c.CoreV1().RESTClient().Post().Resource("pods").Namespace(shell.Namespace).Name(shell.Pod)
	if image := strings.TrimSpace(shell.DebugImage); image != "" {
		fmt.Fprintf(tty.Output, "\x1b[2mPreparing %s…\x1b[0m\r\n", image)
		name, err := startDebugger(ctx, c, shell, image)
		if err != nil {
			return err
		}
		request = request.SubResource("attach").VersionedParams(&corev1.PodAttachOptions{Container: name, Stdin: true, Stdout: true, TTY: true}, scheme.ParameterCodec)
	} else {
		command := strings.Fields(shell.Command)
		if len(command) == 0 {
			command = []string{"sh", "-c", defaultShell}
		}
		request = request.SubResource("exec").VersionedParams(&corev1.PodExecOptions{Container: shell.Container, Command: command, Stdin: true, Stdout: true, TTY: true}, scheme.ParameterCodec)
	}

	config, err := clientcmd.RESTConfigFromKubeConfig(kubeconfig)
	if err != nil {
		return domain.NewError(domain.CodeInvalid, "The kubeconfig could not be read", err)
	}
	spdy, err := remotecommand.NewSPDYExecutor(config, "POST", request.URL())
	if err != nil {
		return err
	}
	socket, err := remotecommand.NewWebSocketExecutor(config, "GET", request.URL().String())
	if err != nil {
		return err
	}
	executor, err := remotecommand.NewFallbackExecutor(socket, spdy, func(err error) bool {
		return httpstream.IsUpgradeFailure(err) || httpstream.IsHTTPSProxyError(err)
	})
	if err != nil {
		return err
	}
	output := &countingWriter{Writer: tty.Output}
	err = executor.StreamWithContext(ctx, remotecommand.StreamOptions{Stdin: tty.Input, Stdout: output, Tty: true, TerminalSizeQueue: sizes{ctx, tty.Resize}})
	return shellError(err, output.n > 0)
}

// shellError tells a failure of the last command in the shell from a shell that could not be opened at all.
func shellError(err error, started bool) error {
	if err == nil {
		return nil
	}
	if exit, ok := errors.AsType[utilexec.CodeExitError](err); ok {
		if started && exit.Code != 126 && exit.Code != 127 {
			return nil
		}
		return domain.NewError(domain.CodeInvalid, "The selected shell could not be started in this container", nil)
	}
	message := err.Error()
	if strings.Contains(message, "executable file not found") || strings.Contains(message, "no such file or directory") {
		return domain.NewError(domain.CodeNotFound, "The selected shell is not available in this container", nil)
	}
	return classify("The shell could not be opened", err)
}

// startDebugger adds a debug container to the pod and waits for it to start. Kubernetes does not allow the
// added container to be removed; it stays in the list until the pod is deleted.
func startDebugger(ctx context.Context, c kubernetes.Interface, shell domain.ShellRequest, image string) (string, error) {
	pod, err := c.CoreV1().Pods(shell.Namespace).Get(ctx, shell.Pod, metav1.GetOptions{})
	if err != nil {
		return "", classify("The pod could not be read", err)
	}
	name := "debugger-" + rand.String(5)
	pod.Spec.EphemeralContainers = append(pod.Spec.EphemeralContainers, corev1.EphemeralContainer{
		EphemeralContainerCommon: corev1.EphemeralContainerCommon{
			Name: name, Image: image, Stdin: true, TTY: true,
			ImagePullPolicy: corev1.PullIfNotPresent, TerminationMessagePolicy: corev1.TerminationMessageReadFile,
		},
		TargetContainerName: shell.Container,
	})
	if _, err := c.CoreV1().Pods(shell.Namespace).UpdateEphemeralContainers(ctx, shell.Pod, pod, metav1.UpdateOptions{}); err != nil {
		return "", classify("The debug container could not be added", err)
	}
	ctx, cancel := context.WithTimeout(ctx, debugStartTimeout)
	defer cancel()
	for {
		pod, err := c.CoreV1().Pods(shell.Namespace).Get(ctx, shell.Pod, metav1.GetOptions{})
		if err != nil {
			return "", classify("The debug container did not start", err)
		}
		for _, s := range pod.Status.EphemeralContainerStatuses {
			if s.Name != name {
				continue
			}
			switch {
			case s.State.Running != nil:
				return name, nil
			case s.State.Terminated != nil:
				return "", domain.NewError(domain.CodeInvalid, "The debug container exited immediately. The image may not include a shell", nil)
			case s.State.Waiting != nil && (s.State.Waiting.Reason == "ErrImagePull" || s.State.Waiting.Reason == "ImagePullBackOff" || s.State.Waiting.Reason == "InvalidImageName"):
				return "", domain.NewError(domain.CodeNotFound, "The image could not be pulled", errors.New(s.State.Waiting.Message))
			}
		}
		select {
		case <-ctx.Done():
			return "", domain.NewError(domain.CodeUnreachable, "The debug container did not start in time", nil)
		case <-time.After(400 * time.Millisecond):
		}
	}
}

type countingWriter struct {
	io.Writer
	n int
}

func (w *countingWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	w.n += n
	return n, err
}

type sizes struct {
	ctx context.Context
	in  <-chan domain.TerminalSize
}

func (s sizes) Next() *remotecommand.TerminalSize {
	select {
	case size := <-s.in:
		return &remotecommand.TerminalSize{Width: size.Cols, Height: size.Rows}
	case <-s.ctx.Done():
		return nil
	}
}

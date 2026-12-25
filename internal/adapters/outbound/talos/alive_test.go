package talos

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gantry/internal/domain"
)

func TestWatch(t *testing.T) {
	gone := status.Error(codes.Unavailable, "missing")
	run := func(answers ...error) (context.Context, context.CancelFunc, chan struct{}) {
		i, drained := 0, make(chan struct{})
		ctx, cancel := watchWith(context.Background(), time.Millisecond, func(context.Context) error {
			if i == len(answers) {
				close(drained)
				i++
			}
			if i > len(answers) {
				return nil
			}
			i++
			return answers[i-1]
		})
		return ctx, cancel, drained
	}

	ctx, cancel, _ := run(gone, status.Error(codes.DeadlineExceeded, "late"), gone)
	defer cancel()
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the dead node was not noticed")
	}
	if err := streamError(ctx, ctx.Err()); err != error(errLost) || domain.CodeOf(err) != domain.CodeUnreachable {
		t.Fatal(err)
	}

	// A short interruption or a permission error does not end the stream.
	ctx, cancel, drained := run(gone, gone, nil, gone, gone, status.Error(codes.PermissionDenied, "permission"), gone, gone)
	<-drained
	if ctx.Err() != nil {
		t.Fatal("a healthy stream was cut")
	}
	cancel()
	if err := streamError(ctx, status.Error(codes.NotFound, "x")); domain.CodeOf(err) != domain.CodeNotFound {
		t.Fatal("a lost connection was reported instead of the stream's own error", err)
	}
}

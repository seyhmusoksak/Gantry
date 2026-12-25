package talos

import (
	"context"
	"time"

	"github.com/siderolabs/talos/pkg/machinery/client"
	"google.golang.org/grpc/codes"

	"gantry/internal/domain"
)

const (
	probeEvery = 5 * time.Second
	probeLimit = 5 * time.Second
	probeFails = 3
)

var errLost = domain.NewError(domain.CodeUnreachable, "Connection to the node was lost", nil)

// watch ties long-running streams to the liveness of the node. A node that loses power does not close the
// stream; without probing, an open shell or event stream would look healthy forever. An ordinary call is used
// for probing because Talos punishes frequent gRPC keepalives by closing the connection.
func watch(ctx context.Context, conn *client.Client, node string) (context.Context, context.CancelFunc) {
	return watchWith(client.WithNode(ctx, node), probeEvery, func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, probeLimit)
		defer cancel()
		_, err := conn.Version(ctx)
		return err
	})
}

func watchWith(parent context.Context, every time.Duration, probe func(context.Context) error) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(parent)
	go func() {
		tick := time.NewTicker(every)
		defer tick.Stop()
		failed := 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			switch client.StatusCode(probe(ctx)) {
			case codes.Unavailable, codes.DeadlineExceeded:
				failed++
			default: // A node that answers is up, even if the answer is a refusal.
				failed = 0
			}
			if failed == probeFails {
				cancel(errLost)
				return
			}
		}
	}()
	return ctx, func() { cancel(nil) }
}

// streamError returns the real cause instead of transport details when an open stream is interrupted.
func streamError(ctx context.Context, err error) error {
	if context.Cause(ctx) == error(errLost) || client.StatusCode(err) == codes.Unavailable {
		return errLost
	}
	return translate(err)
}

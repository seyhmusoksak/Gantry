package talos

import (
	"context"
	"errors"
	"sync"

	"github.com/siderolabs/talos/pkg/machinery/client"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// Client keeps a single gRPC connection per cluster.
type Client struct {
	mu      sync.Mutex
	clients map[string]*client.Client
}

func New() *Client { return &Client{clients: map[string]*client.Client{}} }

func (c *Client) conn(t ports.Target) (*client.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.clients[t.Cluster.ID]; ok {
		return existing, nil
	}
	cfg, err := clientconfig.FromBytes(t.Credentials.Talosconfig)
	if err != nil {
		return nil, domain.NewError(domain.CodeInvalid, "The stored talosconfig could not be read", err)
	}
	created, err := client.New(context.Background(), client.WithConfig(cfg),
		client.WithContextName(t.Cluster.Context), client.WithDefaultGRPCDialOptions())
	if err != nil {
		return nil, domain.NewError(domain.CodeInvalid, "The Talos client could not be initialized", err)
	}
	c.clients[t.Cluster.ID] = created
	return created, nil
}

// Forget closes the connection of the cluster.
func (c *Client) Forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.clients[id]; ok {
		_ = existing.Close()
		delete(c.clients, id)
	}
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, existing := range c.clients {
		_ = existing.Close()
		delete(c.clients, id)
	}
}

// translate turns gRPC errors into domain errors the user can understand.
func translate(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return domain.NewError(domain.CodeUnreachable, "Request timed out: the node did not respond", nil)
	}
	message := errors.New(status.Convert(err).Message())
	switch client.StatusCode(err) {
	case codes.DeadlineExceeded:
		return domain.NewError(domain.CodeUnreachable, "Request timed out: the node did not respond", nil)
	case codes.Unavailable:
		return domain.NewError(domain.CodeUnreachable, "Connection failed", message)
	case codes.PermissionDenied, codes.Unauthenticated:
		return domain.NewError(domain.CodeDenied, "This talosconfig does not grant sufficient permissions", message)
	case codes.NotFound:
		return domain.NewError(domain.CodeNotFound, "Not found", message)
	}
	return domain.NewError(domain.CodeInternal, "Talos API error", message)
}

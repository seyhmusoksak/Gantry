package kube

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestForgetClosesConnections(t *testing.T) {
	var open atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"gitVersion":"v1.38.0"}`)
	}))
	server.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		switch s {
		case http.StateNew:
			open.Add(1)
		case http.StateClosed:
			open.Add(-1)
		}
	}
	server.Start()
	defer server.Close()

	r := New()
	c, err := r.client("a", fmt.Appendf(nil, `{"apiVersion":"v1","kind":"Config","current-context":"x",
"clusters":[{"name":"x","cluster":{"server":%q}}],"users":[{"name":"x","user":{}}],
"contexts":[{"name":"x","context":{"cluster":"x","user":"x"}}]}`, server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := serverVersion(context.Background(), c); err != nil || open.Load() != 1 {
		t.Fatalf("connection was not opened: %d %v", open.Load(), err)
	}
	r.Forget("a")
	for deadline := time.Now().Add(2 * time.Second); open.Load() != 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("connection was left open")
		}
	}
}

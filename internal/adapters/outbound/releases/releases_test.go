package releases

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"gantry/internal/domain"
)

func TestSource(t *testing.T) {
	broken := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case broken:
			w.WriteHeader(http.StatusBadGateway)
		case r.URL.Path == "/versions":
			_, _ = w.Write([]byte(`["v1.14.8","v1.14.9"]`))
		case r.URL.Path == "/stable-1.38.txt":
			_, _ = w.Write([]byte("v1.38.0\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	s := Source{srv.URL + "/versions", srv.URL + "/stable-", srv.Client()}
	ctx := context.Background()
	if got, err := s.Talos(ctx); err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	current := domain.Version{Major: 1, Minor: 38}
	if got, err := s.Kubernetes(ctx, current); err != nil || !slices.Equal(got, []string{"v1.38.0"}) {
		t.Fatal("an unpublished minor must be skipped:", got, err)
	}
	broken = true
	if _, err := s.Kubernetes(ctx, current); domain.CodeOf(err) != domain.CodeUnreachable {
		t.Fatal("a server error must not look like being up to date:", err)
	}
}

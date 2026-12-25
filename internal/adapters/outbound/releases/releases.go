// Package releases finds the published Talos and Kubernetes versions on the internet.
package releases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gantry/internal/domain"
)

// errMissing reports that the requested minor has not been published yet.
var errMissing = errors.New("not released")

type Source struct {
	TalosURL      string // version list of the Image Factory
	KubernetesURL string // a name such as "1.36.txt" is appended
	HTTP          *http.Client
}

func New() Source {
	return Source{
		TalosURL:      "https://factory.talos.dev/versions",
		KubernetesURL: "https://dl.k8s.io/release/stable-",
		HTTP:          &http.Client{Timeout: 10 * time.Second},
	}
}

func (s Source) Talos(ctx context.Context) ([]string, error) {
	raw, err := s.get(ctx, s.TalosURL)
	if err != nil {
		return nil, offline(err)
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, offline(err)
	}
	return out, nil
}

func (s Source) Kubernetes(ctx context.Context, current domain.Version) ([]string, error) {
	var out []string
	for _, minor := range []int{current.Minor, current.Minor + 1} {
		raw, err := s.get(ctx, fmt.Sprintf("%s%d.%d.txt", s.KubernetesURL, current.Major, minor))
		if errors.Is(err, errMissing) {
			continue
		}
		if err != nil {
			return nil, offline(err)
		}
		out = append(out, strings.TrimSpace(string(raw)))
	}
	return out, nil
}

func (s Source) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck
	switch resp.StatusCode {
	case http.StatusOK:
		return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	case http.StatusNotFound:
		return nil, errMissing
	}
	return nil, errors.New(resp.Status)
}

func offline(err error) error {
	return domain.NewError(domain.CodeUnreachable, "Available releases could not be retrieved", err)
}

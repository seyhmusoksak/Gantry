package wailsapi

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gantry/internal/app"
	"gantry/internal/domain"
)

const (
	eventPackets      = "capture:packets"
	eventCaptureEnded = "capture:ended"
)

type CapturedPackets struct {
	CaptureID string          `json:"captureId"`
	Packets   []domain.Packet `json:"packets"`
}

type CaptureEnded struct {
	CaptureID string `json:"captureId"`
	Error     string `json:"error"`
}

func init() {
	application.RegisterEvent[CapturedPackets](eventPackets)
	application.RegisterEvent[CaptureEnded](eventCaptureEnded)
}

func (EventSink) Packets(id string, packets []domain.Packet) {
	application.Get().Event.Emit(eventPackets, CapturedPackets{id, packets})
}

func (EventSink) CaptureEnded(id string, err error) {
	ended := CaptureEnded{CaptureID: id}
	if err != nil {
		ended.Error = err.Error()
	}
	application.Get().Event.Emit(eventCaptureEnded, ended)
}

// CaptureService exposes packet capture to the interface.
type CaptureService struct{ captures *app.Captures }

func NewCaptureService(c *app.Captures) *CaptureService { return &CaptureService{c} }

func (s *CaptureService) Start(ctx context.Context, id, clusterID, node string, request domain.CaptureRequest) error {
	return s.captures.Start(ctx, id, clusterID, node, request)
}

func (s *CaptureService) Stop(id string) { s.captures.Stop(id) }

func (s *CaptureService) Discard(id string) error { return s.captures.Discard(id) }

func (s *CaptureService) Packet(ctx context.Context, id string, index int) (string, error) {
	return s.captures.Packet(ctx, id, index)
}

func (s *CaptureService) PodTarget(ctx context.Context, clusterID, node, namespace, pod string) (domain.CaptureRequest, error) {
	return s.captures.PodTarget(ctx, clusterID, node, namespace, pod)
}

// Save returns the path of the saved file, or an empty string if the user cancels.
func (s *CaptureService) Save(id, name string) (string, error) {
	path, err := application.Get().Dialog.SaveFile().SetFilename(name).CanCreateDirectories(true).
		AddFilter("Packet capture", "*.pcap").PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	return path, s.captures.Save(id, path)
}

func (s *CaptureService) ServiceShutdown() error { return s.captures.Shutdown() }

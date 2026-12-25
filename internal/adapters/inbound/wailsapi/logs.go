package wailsapi

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"gantry/internal/app"
)

const (
	eventLogLines = "log:lines"
	eventLogEnded = "log:ended"
)

type LogLines struct {
	StreamID string   `json:"streamId"`
	Lines    []string `json:"lines"`
}

type LogEnded struct {
	StreamID string `json:"streamId"`
	Error    string `json:"error"`
}

func init() {
	application.RegisterEvent[LogLines](eventLogLines)
	application.RegisterEvent[LogEnded](eventLogEnded)
}

// EventSink turns log lines into Wails events.
type EventSink struct{}

func (EventSink) LogLines(id string, lines []string) {
	application.Get().Event.Emit(eventLogLines, LogLines{id, lines})
}

func (EventSink) LogEnded(id string, err error) {
	ended := LogEnded{StreamID: id}
	if err != nil {
		ended.Error = err.Error()
	}
	application.Get().Event.Emit(eventLogEnded, ended)
}

// LogService exposes live log streams to the interface.
type LogService struct{ logs *app.Logs }

func NewLogService(l *app.Logs) *LogService { return &LogService{l} }

func (s *LogService) Start(streamID, clusterID, node, service string) error {
	return s.logs.Start(streamID, clusterID, node, service)
}

func (s *LogService) Stop(streamID string) { s.logs.Stop(streamID) }

// ServiceShutdown releases the open streams when the application quits.
func (s *LogService) ServiceShutdown() error {
	s.logs.StopAll()
	return nil
}

var _ interface {
	ServiceShutdown() error
} = (*LogService)(nil)

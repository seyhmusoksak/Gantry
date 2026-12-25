package wailsapi

import (
	"encoding/base64"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gantry/internal/app"
	"gantry/internal/domain"
)

const (
	eventTerminalData  = "terminal:data"
	eventTerminalEnded = "terminal:ended"
)

// TerminalData is the output of a shell. It is carried as base64 because multi-byte characters can be split.
type TerminalData struct {
	ID   string `json:"id"`
	Data string `json:"data"`
}

type TerminalEnded struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

func init() {
	application.RegisterEvent[TerminalData](eventTerminalData)
	application.RegisterEvent[TerminalEnded](eventTerminalEnded)
}

func (EventSink) TerminalData(id string, data []byte) {
	application.Get().Event.Emit(eventTerminalData, TerminalData{id, base64.StdEncoding.EncodeToString(data)})
}

func (EventSink) TerminalEnded(id string, err error) {
	ended := TerminalEnded{ID: id}
	if err != nil {
		ended.Error = err.Error()
	}
	application.Get().Event.Emit(eventTerminalEnded, ended)
}

// TerminalService exposes the built-in shells to the interface.
type TerminalService struct{ terminals *app.Terminals }

func NewTerminalService(t *app.Terminals) *TerminalService { return &TerminalService{t} }

func (s *TerminalService) Open(id string, request domain.TerminalRequest, cols, rows uint16) error {
	return s.terminals.Open(id, request, domain.TerminalSize{Cols: cols, Rows: rows})
}

func (s *TerminalService) Write(id, data string) error { return s.terminals.Write(id, []byte(data)) }

func (s *TerminalService) Resize(id string, cols, rows uint16) {
	s.terminals.Resize(id, domain.TerminalSize{Cols: cols, Rows: rows})
}

func (s *TerminalService) Close(id string) { s.terminals.Close(id) }

// ServiceShutdown closes the open shells when the application quits.
func (s *TerminalService) ServiceShutdown() error {
	s.terminals.CloseAll()
	return nil
}

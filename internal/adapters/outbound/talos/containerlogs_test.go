package talos

import (
	"strings"
	"testing"
)

func TestCRILine(t *testing.T) {
	a, text := criLine("2026-12-25T13:41:58.37023934Z stdout F welcome  café", "")
	if a.IsZero() || !strings.HasSuffix(text, ":41:58  welcome  café") {
		t.Fatal(a, text)
	}
	if _, text := criLine("2026-12-25T13:41:58Z stdout F x", "web"); !strings.HasSuffix(text, ":41:58  [web]  x") {
		t.Fatal(text)
	}
	// Fractions of a second are shortened, so comparing them as text would sort them wrongly.
	if b, _ := criLine("2026-12-25T13:41:58.370239341Z stderr F x", ""); !b.After(a) {
		t.Fatal(a, b)
	}
	if at, text := criLine("a plain line, not stdout F", ""); !at.IsZero() || text != "a plain line, not stdout F" {
		t.Fatal(at, text)
	}
}

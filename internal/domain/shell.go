package domain

import "strings"

// ShellRequest describes the shell to open in a container.
type ShellRequest struct {
	Namespace string `json:"namespace"`
	Pod       string `json:"pod"`
	Container string `json:"container"`
	// If Command is empty, bash is opened, or sh if there is no bash.
	Command string `json:"command"`
	// If DebugImage is set, the shell opens in this image, added next to the container. This is how
	// containers without any shell are examined.
	DebugImage string `json:"debugImage"`
}

func (r ShellRequest) Validate() error {
	for _, v := range []string{r.Namespace, r.Pod, r.Container} {
		if v == "" || strings.HasPrefix(v, "-") {
			return NewError(CodeInvalid, "No container selected", nil)
		}
	}
	if strings.HasPrefix(strings.TrimSpace(r.DebugImage), "-") {
		return NewError(CodeInvalid, "Invalid image reference: "+r.DebugImage, nil)
	}
	return nil
}

// Shells are the shells looked for in containers; earlier entries are preferred.
var Shells = []string{"bash", "zsh", "fish", "ash", "sh"}

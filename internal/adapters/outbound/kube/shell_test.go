package kube

import (
	"errors"
	"testing"

	utilexec "k8s.io/client-go/util/exec"

	"gantry/internal/domain"
)

func TestShellError(t *testing.T) {
	exit := func(code int) error { return utilexec.CodeExitError{Err: errors.New("x"), Code: code} }
	for _, c := range []struct {
		err     error
		started bool
		want    domain.Code
	}{
		{nil, true, ""},
		{exit(1), true, ""}, // The last command failed, the shell exited normally.
		{exit(127), true, domain.CodeInvalid},
		{exit(1), false, domain.CodeInvalid},
		{errors.New(`exec: "bash": executable file not found in $PATH`), false, domain.CodeNotFound},
	} {
		err := shellError(c.err, c.started)
		if (err == nil) != (c.want == "") || err != nil && domain.CodeOf(err) != c.want {
			t.Errorf("%v → %v", c.err, err)
		}
	}
}

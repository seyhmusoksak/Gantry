package talos

import (
	"context"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/config"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

// ReadConfig reads the configuration written to disk. It includes a change that is waiting for the next boot;
// otherwise the next edit would delete that change.
func (c *Client) ReadConfig(ctx context.Context, t ports.Target, node string) ([]byte, error) {
	conn, err := c.conn(t)
	if err != nil {
		return nil, err
	}
	ctx = client.WithNode(ctx, node)
	cfg, err := safe.StateGetByID[*config.MachineConfig](ctx, conn.State(), config.PersistentID)
	if state.IsNotFoundError(err) {
		cfg, err = safe.StateGetByID[*config.MachineConfig](ctx, conn.State(), config.ActiveID)
	}
	if err != nil {
		return nil, translate(err)
	}
	raw, err := cfg.Container().Bytes()
	if err != nil {
		return nil, domain.NewError(domain.CodeInternal, "The machine configuration could not be read", err)
	}
	return raw, nil
}

func (c *Client) ApplyConfig(ctx context.Context, t ports.Target, node string, content []byte, when ports.ApplyWhen) (domain.ConfigChange, error) {
	conn, err := c.conn(t)
	if err != nil {
		return domain.ConfigChange{}, err
	}
	req := &machineapi.ApplyConfigurationRequest{Data: content, Mode: machineapi.ApplyConfigurationRequest_NO_REBOOT}
	switch when {
	case ports.ApplyNow:
	case ports.ApplyDryRun:
		// AUTO also reports whether a reboot is needed; it is not applied because this is a dry run.
		req.DryRun, req.Mode = true, machineapi.ApplyConfigurationRequest_AUTO
	case ports.ApplyNextBoot:
		req.Mode = machineapi.ApplyConfigurationRequest_STAGED
	default:
		return domain.ConfigChange{}, domain.NewError(domain.CodeInvalid, "Unknown apply mode", nil)
	}
	resp, err := conn.ApplyConfiguration(client.WithNode(ctx, node), req)
	if err != nil {
		return domain.ConfigChange{}, translate(err)
	}
	out := domain.ConfigChange{Warnings: []string{}}
	for _, m := range resp.GetMessages() {
		out.Details = m.GetModeDetails()
		out.Warnings = append(out.Warnings, m.GetWarnings()...)
	}
	return out, nil
}

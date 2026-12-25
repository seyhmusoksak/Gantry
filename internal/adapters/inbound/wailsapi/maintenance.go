package wailsapi

import (
	"context"

	"gantry/internal/app"
	"gantry/internal/domain"
	"gantry/internal/ports"
)

// BackupService exposes backups to the interface.
type BackupService struct {
	backups  *app.Backups
	restores *app.Restores
}

func NewBackupService(b *app.Backups, r *app.Restores) *BackupService { return &BackupService{b, r} }

func (s *BackupService) RestorePlan(ctx context.Context, clusterID, id string) (domain.RestorePlan, error) {
	return s.restores.Plan(ctx, clusterID, id)
}

func (s *BackupService) Restore(ctx context.Context, clusterID, id, confirm string) (domain.Job, error) {
	return s.restores.Start(ctx, clusterID, id, confirm)
}

func (s *BackupService) List(clusterID string) ([]domain.Backup, error) {
	return s.backups.List(clusterID)
}

func (s *BackupService) CreateEtcd(ctx context.Context, clusterID string) (domain.Backup, error) {
	return s.backups.Etcd(ctx, clusterID)
}

func (s *BackupService) Reveal(clusterID, id string) error { return s.backups.Reveal(clusterID, id) }

func (s *BackupService) Delete(clusterID, id string) error { return s.backups.Delete(clusterID, id) }

// EtcdService exposes etcd maintenance to the interface.
type EtcdService struct{ etcd *app.Etcd }

func NewEtcdService(e *app.Etcd) *EtcdService { return &EtcdService{e} }

func (s *EtcdService) MoveLeader(ctx context.Context, clusterID, memberID string) error {
	return s.etcd.MoveLeader(ctx, clusterID, memberID)
}

func (s *EtcdService) RemoveMember(ctx context.Context, clusterID, memberID, confirm string) error {
	return s.etcd.RemoveMember(ctx, clusterID, memberID, confirm)
}

func (s *EtcdService) Rejoin(ctx context.Context, clusterID, node, confirm string) (domain.Job, error) {
	return s.etcd.Rejoin(ctx, clusterID, node, confirm)
}

func (s *EtcdService) Defragment(ctx context.Context, clusterID string, memberIDs []string) (domain.Job, error) {
	return s.etcd.Defragment(ctx, clusterID, memberIDs)
}

// ConfigService exposes the machine configuration to the interface.
type ConfigService struct {
	configs *app.Configs
	proxies *app.Proxies
}

func NewConfigService(c *app.Configs, p *app.Proxies) *ConfigService { return &ConfigService{c, p} }

func (s *ConfigService) Proxy(ctx context.Context, clusterID, node string) (domain.NodeProxy, error) {
	return s.proxies.Get(ctx, clusterID, node)
}

func (s *ConfigService) SetProxy(ctx context.Context, clusterID string, nodes []string, proxy domain.Proxy) error {
	return s.proxies.Set(ctx, clusterID, nodes, proxy)
}

func (s *ConfigService) Read(ctx context.Context, clusterID, node string) (domain.MachineConfig, error) {
	return s.configs.Read(ctx, clusterID, node)
}

func (s *ConfigService) Preview(ctx context.Context, clusterID, node, content string) (domain.ConfigChange, error) {
	return s.configs.Preview(ctx, clusterID, node, content)
}

func (s *ConfigService) Apply(ctx context.Context, clusterID, node, content, baseRevision, when string) (domain.ConfigChange, error) {
	return s.configs.Apply(ctx, clusterID, node, content, baseRevision, ports.ApplyWhen(when))
}

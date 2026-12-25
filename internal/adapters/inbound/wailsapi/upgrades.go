package wailsapi

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gantry/internal/app"
	"gantry/internal/domain"
)

const (
	eventJobChanged  = "job:changed"
	eventQuitBlocked = "quit:blocked"
)

func init() {
	application.RegisterEvent[domain.Job](eventJobChanged)
	application.RegisterEvent[application.Void](eventQuitBlocked)
}

func (EventSink) JobChanged(job domain.Job) { application.Get().Event.Emit(eventJobChanged, job) }

// QuitGuard keeps the application from quitting while a job is running and tells the interface why.
func QuitGuard(jobs *app.Jobs) (mayQuit func() bool) {
	return func() bool {
		if !jobs.Running() {
			return true
		}
		application.Get().Event.Emit(eventQuitBlocked)
		return false
	}
}

// UpgradeService exposes upgrades and running jobs to the interface.
type UpgradeService struct {
	upgrades *app.Upgrades
	jobs     *app.Jobs
}

func NewUpgradeService(u *app.Upgrades, j *app.Jobs) *UpgradeService { return &UpgradeService{u, j} }

func (s *UpgradeService) Paths(ctx context.Context, clusterID string) (app.Paths, error) {
	return s.upgrades.Paths(ctx, clusterID)
}

func (s *UpgradeService) Plan(ctx context.Context, clusterID, kind string) (domain.UpgradePlan, error) {
	return s.upgrades.Plan(ctx, clusterID, domain.UpgradeKind(kind))
}

func (s *UpgradeService) Start(ctx context.Context, clusterID, kind, version string, acknowledged bool) (domain.Job, error) {
	return s.upgrades.Start(ctx, clusterID, domain.UpgradeKind(kind), version, acknowledged)
}

func (s *UpgradeService) Jobs() []domain.Job { return s.jobs.List() }

func (s *UpgradeService) Stop(jobID string) error { return s.jobs.Stop(jobID) }

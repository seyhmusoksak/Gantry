package domain

import "time"

type JobState string

const (
	JobPending   JobState = "pending"
	JobRunning   JobState = "running"
	JobSucceeded JobState = "succeeded"
	JobFailed    JobState = "failed"
	JobStopped   JobState = "stopped"
)

// JobArea is the cluster section in which the interface follows the job.
type JobArea string

const (
	AreaUpgrades JobArea = "upgrades"
	AreaEtcd     JobArea = "etcd"
	AreaBackups  JobArea = "backups"
)

// JobStage is a part of a step with its own duration and log.
type JobStage struct {
	Title      string     `json:"title"`
	State      JobState   `json:"state"`
	Log        []string   `json:"log"`
	StartedAt  *time.Time `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`
}

// JobStep is a part of the job that is meaningful on its own, such as a node or the backup.
type JobStep struct {
	Title  string     `json:"title"`
	State  JobState   `json:"state"`
	Stages []JobStage `json:"stages"`
}

// NewJobStep creates a pending step whose stages are all known from the start.
func NewJobStep(title string, stages ...string) JobStep {
	step := JobStep{Title: title, State: JobPending}
	for _, s := range stages {
		step.Stages = append(step.Stages, JobStage{Title: s, State: JobPending, Log: []string{}})
	}
	return step
}

// Job is a long operation running in the background.
type Job struct {
	ID         string     `json:"id"`
	ClusterID  string     `json:"clusterId"`
	Title      string     `json:"title"`
	Area       JobArea    `json:"area"`
	State      JobState   `json:"state"`
	Steps      []JobStep  `json:"steps"`
	Error      string     `json:"error"`
	Stoppable  bool       `json:"stoppable"`
	Stopping   bool       `json:"stopping"`
	StartedAt  time.Time  `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`
}

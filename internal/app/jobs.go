package app

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	stageLogLines  = 400
	jobPublishRate = 200 * time.Millisecond
)

// JobSink is the inbound adapter that receives the progress of jobs.
type JobSink interface{ JobChanged(domain.Job) }

// Jobs runs long operations independently of the interface. Only one job runs on a cluster at a time.
type Jobs struct {
	sink  JobSink
	awake ports.Awake

	mu     sync.Mutex
	latest map[string]*jobRun // last job of each cluster
}

func NewJobs(sink JobSink, awake ports.Awake) *Jobs {
	return &Jobs{sink: sink, awake: awake, latest: map[string]*jobRun{}}
}

// jobRun is what a running job uses to report its own state.
type jobRun struct {
	mu    sync.Mutex
	job   domain.Job
	dirty bool
}

func (r *jobRun) snapshot() domain.Job {
	job := r.job
	job.Steps = slices.Clone(r.job.Steps)
	for i := range job.Steps {
		job.Steps[i].Stages = slices.Clone(job.Steps[i].Stages)
		for k := range job.Steps[i].Stages {
			job.Steps[i].Stages[k].Log = slices.Clone(job.Steps[i].Stages[k].Log)
		}
	}
	return job
}

func (r *jobRun) change(f func(*domain.Job)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f(&r.job)
	r.dirty = true
}

// begin finishes the running stage successfully and starts the given one. A stage that is already running
// does not start again.
func (r *jobRun) begin(step int, title string) {
	r.change(func(j *domain.Job) {
		if s := runningStage(j); s != nil {
			if s.Title == title && j.Steps[step].State == domain.JobRunning {
				return
			}
			endStage(s, domain.JobSucceeded)
		}
		stages := j.Steps[step].Stages
		if i := slices.IndexFunc(stages, func(s domain.JobStage) bool { return s.Title == title }); i >= 0 {
			now := time.Now()
			stages[i].State, stages[i].StartedAt = domain.JobRunning, &now
		}
		j.Steps[step].State = domain.JobRunning
	})
}

// done finishes the step successfully together with its running stage.
func (r *jobRun) done(step int) {
	r.change(func(j *domain.Job) {
		if s := runningStage(j); s != nil {
			endStage(s, domain.JobSucceeded)
		}
		j.Steps[step].State = domain.JobSucceeded
	})
}

// log writes the line to the log of the running stage.
func (r *jobRun) log(line string) {
	r.change(func(j *domain.Job) {
		if s := runningStage(j); s != nil {
			appendLog(s, line)
		}
	})
}

// changes returns a logger that writes identical consecutive lines only once.
func (r *jobRun) changes() func(string) {
	last := ""
	return func(line string) {
		if line != last {
			last = line
			r.log(line)
		}
	}
}

func runningStage(j *domain.Job) *domain.JobStage {
	for i := range j.Steps {
		for k := range j.Steps[i].Stages {
			if s := &j.Steps[i].Stages[k]; s.State == domain.JobRunning {
				return s
			}
		}
	}
	return nil
}

func endStage(s *domain.JobStage, state domain.JobState) {
	now := time.Now()
	s.State, s.FinishedAt = state, &now
}

func (r *jobRun) stopRequested() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.job.Stopping
}

func appendLog(s *domain.JobStage, text string) {
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			s.Log = append(s.Log, time.Now().Format("15:04:05")+"  "+line)
		}
	}
	if extra := len(s.Log) - stageLogLines; extra > 0 {
		s.Log = slices.Clone(s.Log[extra:])
	}
}

// errStopped reports that the job ended at a safe point at the user's request.
var errStopped = domain.NewError(domain.CodeInvalid, "Stopped by the user", nil)

func (j *Jobs) start(job domain.Job, work func(context.Context, *jobRun) error) (domain.Job, error) {
	job.ID, job.State, job.StartedAt = rand.Text(), domain.JobRunning, time.Now()
	run := &jobRun{job: job}
	j.mu.Lock()
	if err := j.ensureIdle(job.ClusterID); err != nil {
		j.mu.Unlock()
		return domain.Job{}, err
	}
	j.latest[job.ClusterID] = run
	j.mu.Unlock()

	initial := run.snapshot()
	go j.run(run, work)
	return initial, nil
}

func (j *Jobs) run(run *jobRun, work func(context.Context, *jobRun) error) {
	release := j.awake.Hold()
	done := make(chan error, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				done <- fmt.Errorf("unexpected error: %v", p)
			}
		}()
		done <- work(context.Background(), run)
	}()

	ticker := time.NewTicker(jobPublishRate)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			run.mu.Lock()
			dirty, snapshot := run.dirty, domain.Job{}
			if run.dirty = false; dirty {
				snapshot = run.snapshot()
			}
			run.mu.Unlock()
			if dirty {
				j.sink.JobChanged(snapshot)
			}
		case err := <-done:
			release()
			run.change(func(job *domain.Job) { finish(job, err) })
			run.mu.Lock()
			snapshot := run.snapshot()
			run.mu.Unlock()
			j.sink.JobChanged(snapshot)
			return
		}
	}
}

func finish(job *domain.Job, err error) {
	now := time.Now()
	job.FinishedAt = &now
	switch err {
	case nil:
		job.State = domain.JobSucceeded
		return
	case errStopped:
		job.State = domain.JobStopped
	default:
		job.State, job.Error = domain.JobFailed, err.Error()
	}
	if s := runningStage(job); s != nil {
		appendLog(s, err.Error())
		endStage(s, job.State)
	}
	for i := range job.Steps {
		if job.Steps[i].State == domain.JobRunning {
			job.Steps[i].State = job.State
		}
	}
}

// List returns the running or the last finished job of each cluster.
func (j *Jobs) List() []domain.Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := []domain.Job{}
	for _, run := range j.latest {
		run.mu.Lock()
		out = append(out, run.snapshot())
		run.mu.Unlock()
	}
	return out
}

// Running reports whether there is a job during which the application must not quit.
func (j *Jobs) Running() bool {
	return slices.ContainsFunc(j.List(), func(job domain.Job) bool { return job.State == domain.JobRunning })
}

// Stop does not interrupt the job; it asks the job to finish before moving on to the next node.
func (j *Jobs) Stop(id string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, run := range j.latest {
		found := false
		run.change(func(job *domain.Job) {
			if found = job.ID == id && job.Stoppable && job.State == domain.JobRunning; found {
				job.Stopping = true
			}
		})
		if found {
			return nil
		}
	}
	return domain.NewError(domain.CodeNotFound, "There is no operation that can be stopped", nil)
}

// EnsureIdle returns an error if a job is running on the cluster.
func (j *Jobs) EnsureIdle(clusterID string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.ensureIdle(clusterID)
}

func (j *Jobs) ensureIdle(clusterID string) error {
	run, ok := j.latest[clusterID]
	if !ok {
		return nil
	}
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.job.State != domain.JobRunning {
		return nil
	}
	return domain.NewError(domain.CodeBusy, "Another operation is in progress on this cluster: "+run.job.Title, nil)
}

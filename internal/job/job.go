package job

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Job struct {
	ID        uuid.UUID
	Type      string
	Payload   json.RawMessage
	Status    JobStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	Attempts  int
}

type JobStatus int

const (
	Pending JobStatus = iota
	Processing
	Completed
	Failed
)

var InvalidTransition = errors.New("Transition not allowed")

func NewJob(jobtype string, payload json.RawMessage) *Job {
	return &Job{
		ID:        uuid.New(),
		Type:      jobtype,
		Payload:   payload,
		Status:    Pending,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Attempts:  0,
	}
}

func Ok(j JobStatus) bool {
	return true
}

func (j *Job) ChangeStatus() error {
	if j.Status == Completed || j.Status == Failed {
		return InvalidTransition
	}
	switch j.Status {
	case Pending:
		j.Status = Processing
	case Processing:
		if !Ok(j.Status) {
			j.Status = Failed
		} else {
			j.Status = Completed
		}
	}
	j.UpdatedAt = time.Now().UTC()
	return nil
}

func (j *Job) Retry() error {
	if j.Status != Failed {
		return InvalidTransition
	}
	j.Status = Pending
	j.UpdatedAt = time.Now().UTC()
	return nil
}

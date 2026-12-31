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

const maxAttempts = 5

var invalidTransition = errors.New("Transition not allowed")
var maxAttemptsExceeds = errors.New("Maximum attemps reached")

func NewJob(jobtype string, payload json.RawMessage) *Job {
	now := time.Now().UTC()
	return &Job{
		ID:        uuid.New(),
		Type:      jobtype,
		Payload:   payload,
		Status:    Pending,
		CreatedAt: now,
		UpdatedAt: now,
		Attempts:  0,
	}
}

func (j *Job) MarkProcessing() error {
	if j.Status != Pending {
		return invalidTransition
	}
	j.Status = Processing
	j.Attempts++
	j.UpdatedAt = time.Now().UTC()
	return nil
}

func (j *Job) MarkFailed() error {
	if j.Status != Processing {
		return invalidTransition
	}
	j.Status = Failed
	j.UpdatedAt = time.Now().UTC()
	return nil
}

func (j *Job) MarkCompleted() error {
	if j.Status != Processing {
		return invalidTransition
	}
	j.Status = Completed
	j.UpdatedAt = time.Now().UTC()
	return nil
}

func (j *Job) Retry() error {
	if j.Status != Failed {
		return invalidTransition
	}
	if j.Attempts >= maxAttempts {
		return maxAttemptsExceeds
	}
	j.Status = Pending
	j.UpdatedAt = time.Now().UTC()
	return nil
}

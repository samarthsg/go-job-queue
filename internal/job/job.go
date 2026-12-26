package job

import (
	"encoding/json"
	"time"
	"uuid"
)

type Job struct {
	ID        uuid.UUID
	Type      string
	Payload   json.RawMessage
	Status    JobStatus
	CreatedAt time.Time
	UpdatedAt time.Time
	Attemtps  int
}

type JobStatus int

const (
	pending JobStatus = iota
	processing
	completed
	failed
)

func NewJob(jobtype string, payload json.RawMessage) *Job {
	return &Job{
		ID:        uuid.New(),
		Type:      jobtype,
		Payload:   payload,
		Status:    pending,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Attemtps:  0,
	}
}

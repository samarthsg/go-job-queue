package job

import (
	"encoding/json"
	"time"
	"uuid"
)

type Job struct {
	ID         uuid.UUID
	Type       string
	Payload    json.RawMessage
	Status     jobStatus
	CreatedAt  time.Time
	UpgradedAt time.Time
	Attemtps   int
}

type jobStatus int

const (
	pending jobStatus = iota
	processing
	completed
	failed
)

func NewJob(jobtype string, payload json.RawMessage) *Job {
	return &Job{
		ID:         uuid.New(),
		Type:       jobtype,
		Payload:    payload,
		Status:     pending,
		CreatedAt:  time.Now().UTC(),
		UpgradedAt: time.Now().UTC(),
		Attemtps:   0,
	}
}

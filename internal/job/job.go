package job

import (
	"encoding/json"
	"time"
)

type job struct {
	Id         int
	Type       string
	ayload     json.RawMessage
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

package job

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"testing"
	"time"
)

func newTestJob(status JobStatus, attempts int, updatedAt time.Time) *Job {
	return &Job{
		ID:        uuid.New(),
		Type:      "send_email",
		Payload:   json.RawMessage(`{"recipient":"user@example.com"}`),
		Status:    status,
		CreatedAt: updatedAt,
		UpdatedAt: updatedAt,
		Attempts:  attempts,
	}
}

func assertTransitionOutcome(
	t *testing.T,
	j *Job,
	beforeUpdated time.Time,
	gotErr error,
	wantErr error,
	wantStatus JobStatus,
	wantAttempts int,
	wantUpdatedChanged bool,
) {
	t.Helper()

	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("error = %v, want %v", gotErr, wantErr)
	}
	if j.Status != wantStatus {
		t.Errorf("status = %v, want %v", j.Status, wantStatus)
	}
	if j.Attempts != wantAttempts {
		t.Errorf("attempts = %d, want %d", j.Attempts, wantAttempts)
	}

	updatedChanged := !j.UpdatedAt.Equal(beforeUpdated)
	if updatedChanged != wantUpdatedChanged {
		t.Errorf("updatedAt changed = %v (before=%v, after=%v), want %v",
			updatedChanged, beforeUpdated, j.UpdatedAt, wantUpdatedChanged)
	}
}

func TestJob_MarkProcessing(t *testing.T) {
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		startStatus    JobStatus
		startAttempts  int
		wantErr        error
		wantStatus     JobStatus
		wantAttempts   int
		wantUpdatedChg bool
	}{
		{
			name:           "pending becomes processing and increments attempts",
			startStatus:    Pending,
			startAttempts:  0,
			wantErr:        nil,
			wantStatus:     Processing,
			wantAttempts:   1,
			wantUpdatedChg: true,
		},
		{
			name:           "processing is rejected",
			startStatus:    Processing,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Processing,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
		{
			name:           "completed is rejected",
			startStatus:    Completed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Completed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
		{
			name:           "failed is rejected",
			startStatus:    Failed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Failed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := newTestJob(tt.startStatus, tt.startAttempts, past)
			gotErr := j.MarkProcessing()
			assertTransitionOutcome(t, j, past, gotErr, tt.wantErr, tt.wantStatus, tt.wantAttempts, tt.wantUpdatedChg)
		})
	}
}

func TestJob_MarkCompleted(t *testing.T) {
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		startStatus    JobStatus
		startAttempts  int
		wantErr        error
		wantStatus     JobStatus
		wantAttempts   int
		wantUpdatedChg bool
	}{
		{
			name:           "processing becomes completed",
			startStatus:    Processing,
			startAttempts:  1,
			wantErr:        nil,
			wantStatus:     Completed,
			wantAttempts:   1,
			wantUpdatedChg: true,
		},
		{
			name:           "pending is rejected",
			startStatus:    Pending,
			startAttempts:  0,
			wantErr:        invalidTransition,
			wantStatus:     Pending,
			wantAttempts:   0,
			wantUpdatedChg: false,
		},
		{
			name:           "completed is rejected",
			startStatus:    Completed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Completed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
		{
			name:           "failed is rejected",
			startStatus:    Failed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Failed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := newTestJob(tt.startStatus, tt.startAttempts, past)
			gotErr := j.MarkCompleted()
			assertTransitionOutcome(t, j, past, gotErr, tt.wantErr, tt.wantStatus, tt.wantAttempts, tt.wantUpdatedChg)
		})
	}
}

func TestJob_MarkFailed(t *testing.T) {
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		startStatus    JobStatus
		startAttempts  int
		wantErr        error
		wantStatus     JobStatus
		wantAttempts   int
		wantUpdatedChg bool
	}{
		{
			name:           "processing becomes failed",
			startStatus:    Processing,
			startAttempts:  1,
			wantErr:        nil,
			wantStatus:     Failed,
			wantAttempts:   1,
			wantUpdatedChg: true,
		},
		{
			name:           "pending is rejected",
			startStatus:    Pending,
			startAttempts:  0,
			wantErr:        invalidTransition,
			wantStatus:     Pending,
			wantAttempts:   0,
			wantUpdatedChg: false,
		},
		{
			name:           "completed is rejected",
			startStatus:    Completed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Completed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
		{
			name:           "failed is rejected",
			startStatus:    Failed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Failed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := newTestJob(tt.startStatus, tt.startAttempts, past)
			gotErr := j.MarkFailed()
			assertTransitionOutcome(t, j, past, gotErr, tt.wantErr, tt.wantStatus, tt.wantAttempts, tt.wantUpdatedChg)
		})
	}
}

func TestJob_Retry(t *testing.T) {
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		startStatus    JobStatus
		startAttempts  int
		wantErr        error
		wantStatus     JobStatus
		wantAttempts   int
		wantUpdatedChg bool
	}{
		{
			name:           "failed under cap becomes pending without changing attempts",
			startStatus:    Failed,
			startAttempts:  1,
			wantErr:        nil,
			wantStatus:     Pending,
			wantAttempts:   1,
			wantUpdatedChg: true,
		},
		{
			name:           "failed at cap is rejected",
			startStatus:    Failed,
			startAttempts:  maxAttempts,
			wantErr:        maxAttemptsExceeds,
			wantStatus:     Failed,
			wantAttempts:   maxAttempts,
			wantUpdatedChg: false,
		},
		{
			name:           "pending is rejected",
			startStatus:    Pending,
			startAttempts:  0,
			wantErr:        invalidTransition,
			wantStatus:     Pending,
			wantAttempts:   0,
			wantUpdatedChg: false,
		},
		{
			name:           "processing is rejected",
			startStatus:    Processing,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Processing,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
		{
			name:           "completed is rejected",
			startStatus:    Completed,
			startAttempts:  1,
			wantErr:        invalidTransition,
			wantStatus:     Completed,
			wantAttempts:   1,
			wantUpdatedChg: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := newTestJob(tt.startStatus, tt.startAttempts, past)
			gotErr := j.Retry()
			assertTransitionOutcome(t, j, past, gotErr, tt.wantErr, tt.wantStatus, tt.wantAttempts, tt.wantUpdatedChg)
		})
	}
}

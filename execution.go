package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type UnifiedJob struct {
	ID                   int64           `db:"id"`
	UnifiedJobTemplateID *int64          `db:"unified_job_template_id"`
	Name                 string          `db:"name"`
	Status               string          `db:"status"`
	CurrentRunID         *uuid.UUID      `db:"current_run_id"`
	CreatedAt            time.Time       `db:"created_at"`
	StartedAt            *time.Time      `db:"started_at"`
	FinishedAt           *time.Time      `db:"finished_at"`
	CancelRequested      bool            `db:"cancel_requested"`
	JobArgs              json.RawMessage `db:"job_args"`
}

type ExecutionRun struct {
	ID                uuid.UUID  `db:"id"`
	UnifiedJobID      int64      `db:"unified_job_id"`
	CreatedAt         time.Time  `db:"created_at"`
	StartedAt         *time.Time `db:"started_at"`
	FinishedAt        *time.Time `db:"finished_at"`
	State             string     `db:"state"`
	LastHeartbeatAt   *time.Time `db:"last_heartbeat_at"`
	LastEventSeq      int64      `db:"last_event_seq"`
	PersistedEventSeq int64      `db:"persisted_event_seq"`
}

type JobEvent struct {
	ID             int64           `db:"id"`
	UnifiedJobID   int64           `db:"unified_job_id"`
	ExecutionRunID uuid.UUID       `db:"execution_run_id"`
	Seq            int64           `db:"seq"`
	EventType      string          `db:"event_type"`
	HostID         *int64          `db:"host_id"`
	TaskName       *string         `db:"task_name"`
	PlayName       *string         `db:"play_name"`
	EventData      json.RawMessage `db:"event_data"`
	StdoutSnippet  *string         `db:"stdout_snippet"`
	CreatedAt      time.Time       `db:"created_at"`
}

type JobHostSummary struct {
	ID           int64      `db:"id"`
	UnifiedJobID int64      `db:"unified_job_id"`
	HostID       int64      `db:"host_id"`
	Changed      int        `db:"changed"`
	Failed       int        `db:"failed"`
	Ok           int        `db:"ok"`
	Skipped      int        `db:"skipped"`
	Unreachable  int        `db:"unreachable"`
	LastEventAt  *time.Time `db:"last_event_at"`
}

type JobOutputChunk struct {
	ID             int64     `db:"id"`
	ExecutionRunID uuid.UUID `db:"execution_run_id"`
	Seq            int64     `db:"seq"`
	StorageKey     string    `db:"storage_key"`
	ByteLength     int       `db:"byte_length"`
	CreatedAt      time.Time `db:"created_at"`
}

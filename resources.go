package models

import (
	"encoding/json"
	"time"
)

type Project struct {
	ID             int64     `db:"id"`
	OrganizationID int64     `db:"organization_id"`
	Name           string    `db:"name"`
	Description    *string   `db:"description"`
	SCMType        string    `db:"scm_type"`
	SCMURL         string    `db:"scm_url"`
	SCMBranch      *string   `db:"scm_branch"`
	CreatedAt      time.Time `db:"created_at"`
	ModifiedAt     time.Time `db:"modified_at"`
}

type Inventory struct {
	ID             int64     `db:"id"`
	OrganizationID int64     `db:"organization_id"`
	Name           string    `db:"name"`
	Description    *string   `db:"description"`
	Kind           string    `db:"kind"`
	Content        *string   `db:"content"`
	CreatedAt      time.Time `db:"created_at"`
	ModifiedAt     time.Time `db:"modified_at"`
}

type Host struct {
	ID             int64           `db:"id"`
	InventoryID    int64           `db:"inventory_id"`
	Name           string          `db:"name"`
	Description    *string         `db:"description"`
	Variables      json.RawMessage `db:"variables"`
	Enabled        bool            `db:"enabled"`
	IsControlNode  bool            `db:"is_control_node"`
	IsRunnerHost   bool            `db:"is_runner_host"`
	RunnerLastSeen *time.Time      `db:"runner_last_seen"`
	RunnerHealthy  bool            `db:"runner_healthy"`
	CreatedAt      time.Time       `db:"created_at"`
	ModifiedAt     time.Time       `db:"modified_at"`
}

type Group struct {
	ID          int64           `db:"id"`
	InventoryID int64           `db:"inventory_id"`
	Name        string          `db:"name"`
	Description *string         `db:"description"`
	Variables   json.RawMessage `db:"variables"`
	CreatedAt   time.Time       `db:"created_at"`
	ModifiedAt  time.Time       `db:"modified_at"`
}

type CredentialType struct {
	ID          int64           `db:"id"`
	Name        string          `db:"name"`
	Description *string         `db:"description"`
	Inputs      json.RawMessage `db:"inputs"`
	Injectors   json.RawMessage `db:"injectors"`
	// Managed marks a system built-in (seeded by the migrator). Managed types are
	// read-only via the API; user-created types are editable/deletable.
	Managed    bool      `db:"managed"`
	CreatedAt  time.Time `db:"created_at"`
	ModifiedAt time.Time `db:"modified_at"`
}

type Credential struct {
	ID               int64           `db:"id"`
	OrganizationID   int64           `db:"organization_id"`
	CredentialTypeID int64           `db:"credential_type_id"`
	Name             string          `db:"name"`
	Description      *string         `db:"description"`
	Inputs           json.RawMessage `db:"inputs"`
	CreatedAt        time.Time       `db:"created_at"`
	ModifiedAt       time.Time       `db:"modified_at"`
}

type JobTemplate struct {
	ID                    int64           `db:"id"`
	OrganizationID        int64           `db:"organization_id"`
	Name                  string          `db:"name"`
	Description           *string         `db:"description"`
	InventoryID           *int64          `db:"inventory_id"`
	ProjectID             *int64          `db:"project_id"`
	Playbook              string          `db:"playbook"`
	PlaybookContent       *string         `db:"playbook_content"`
	UnifiedJobTemplateID  *int64          `db:"unified_job_template_id"`
	CredentialID          *int64          `db:"credential_id"`
	ExecutionPackID       *int64          `db:"execution_pack_id"`
	Forks                 int             `db:"forks"`
	JobType               string          `db:"job_type"`
	Verbosity             int             `db:"verbosity"`
	ExtraVars             json.RawMessage `db:"extra_vars"`
	JobLimit              string          `db:"job_limit"`
	AskVariablesOnLaunch  bool            `db:"ask_variables_on_launch"`
	AskLimitOnLaunch      bool            `db:"ask_limit_on_launch"`
	AskInventoryOnLaunch  bool            `db:"ask_inventory_on_launch"`
	AskCredentialOnLaunch bool            `db:"ask_credential_on_launch"`
	SurveyEnabled         bool            `db:"survey_enabled"`
	SurveySpec            json.RawMessage `db:"survey_spec"`
	WebhookEnabled        bool            `db:"webhook_enabled"`
	WebhookService        string          `db:"webhook_service"`
	WebhookKey            string          `db:"webhook_key"`
	UseFactCache          bool            `db:"use_fact_cache"`
	AllowSimultaneous     bool            `db:"allow_simultaneous"`
	CreatedAt             time.Time       `db:"created_at"`
	ModifiedAt            time.Time       `db:"modified_at"`
}

type Schedule struct {
	ID                   int64           `db:"id"`
	Name                 string          `db:"name"`
	Description          *string         `db:"description"`
	UnifiedJobTemplateID *int64          `db:"unified_job_template_id"`
	WorkflowTemplateID   *int64          `db:"workflow_template_id"`
	InventorySourceID    *int64          `db:"inventory_source_id"`
	ActorUserID          *int64          `db:"actor_user_id"`
	RRule                string          `db:"rrule"`
	NextRun              time.Time       `db:"next_run"`
	Enabled              bool            `db:"enabled"`
	ExtraVars            json.RawMessage `db:"extra_vars"`
	CreatedAt            time.Time       `db:"created_at"`
	ModifiedAt           time.Time       `db:"modified_at"`
}

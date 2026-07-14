package models

import (
	"encoding/json"
	"time"
)

type Organization struct {
	ID          int64     `db:"id"`
	Name        string    `db:"name"`
	Description *string   `db:"description"`
	CreatedAt   time.Time `db:"created_at"`
	ModifiedAt  time.Time `db:"modified_at"`
}

type User struct {
	ID              int64      `db:"id"`
	Username        string     `db:"username"`
	PasswordHash    string     `db:"password_hash"`
	FirstName       *string    `db:"first_name"`
	LastName        *string    `db:"last_name"`
	Email           *string    `db:"email"`
	IsSuperuser     bool       `db:"is_superuser"`
	IsSystemAuditor bool       `db:"is_system_auditor"`
	IsActive        bool       `db:"is_active"`
	LdapDN          *string    `db:"ldap_dn"`
	LdapSyncedAt    *time.Time `db:"ldap_synced_at"`
	CreatedAt       time.Time  `db:"created_at"`
	ModifiedAt      time.Time  `db:"modified_at"`
}

type Team struct {
	ID             int64     `db:"id"`
	OrganizationID int64     `db:"organization_id"`
	Name           string    `db:"name"`
	Description    *string   `db:"description"`
	CreatedAt      time.Time `db:"created_at"`
	ModifiedAt     time.Time `db:"modified_at"`
}

type Role struct {
	ID          int64           `db:"id"`
	Name        string          `db:"name"`
	Description *string         `db:"description"`
	Permissions json.RawMessage `db:"permissions"`
}

type TeamMember struct {
	ID        int64     `db:"id"`
	TeamID    int64     `db:"team_id"`
	UserID    int64     `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
}

type RoleBinding struct {
	ID             int64     `db:"id"`
	RoleID         int64     `db:"role_id"`
	UserID         *int64    `db:"user_id"`
	TeamID         *int64    `db:"team_id"`
	OrganizationID *int64    `db:"organization_id"`
	CreatedAt      time.Time `db:"created_at"`
}

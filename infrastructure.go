package models

import (
	"time"
)

type InstanceGroup struct {
	ID         int64     `db:"id"`
	Name       string    `db:"name"`
	CreatedAt  time.Time `db:"created_at"`
	ModifiedAt time.Time `db:"modified_at"`
}

type Instance struct {
	ID            int64      `db:"id"`
	Hostname      string     `db:"hostname"`
	Version       *string    `db:"version"`
	Capacity      int        `db:"capacity"`
	Enabled       bool       `db:"enabled"`
	InstanceType  string     `db:"instance_type"` // executor, controller, hybrid
	Healthy       bool       `db:"healthy"`
	LastHeartbeat *time.Time `db:"last_heartbeat"`
	IPAddress     *string    `db:"ip_address"`
	CreatedAt     time.Time  `db:"created_at"`
	ModifiedAt    time.Time  `db:"modified_at"`
}

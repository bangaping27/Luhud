package store

import (
	"time"

	"github.com/google/uuid"
)

type ServiceType string

const (
	TypeHTTP ServiceType = "HTTP"
	TypeTCP  ServiceType = "TCP"
	TypeGRPC ServiceType = "GRPC"
)

type CheckStatus string

const (
	StatusHealthy  CheckStatus = "HEALTHY"
	StatusDegraded CheckStatus = "DEGRADED"
	StatusDown     CheckStatus = "DOWN"
)

type Service struct {
	ID          uuid.UUID   `json:"id" db:"id"`
	Name        string      `json:"name" db:"name"`
	Type        ServiceType `json:"type" db:"service_type"`
	Target      string      `json:"target" db:"target"` // URL, IP:Port, etc
	Interval    int         `json:"interval" db:"check_interval"` // In seconds
	Timeout     int         `json:"timeout" db:"timeout"`       // In seconds
	Retries     int         `json:"retries" db:"retries"`
	IsEnabled   bool        `json:"is_enabled" db:"is_enabled"`
	LastStatus  CheckStatus `json:"last_status" db:"last_status"`
	LastChecked time.Time   `json:"last_checked" db:"last_checked"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
}

type ServiceCheckResult struct {
	ID        uuid.UUID   `json:"id" db:"id"`
	ServiceID uuid.UUID   `json:"service_id" db:"service_id"`
	Status    CheckStatus `json:"status" db:"status"`
	Latency   int64       `json:"latency_ms" db:"latency_ms"`
	Error     string      `json:"error,omitempty" db:"error"`
	CheckedAt time.Time   `json:"checked_at" db:"checked_at"`
}

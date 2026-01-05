package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Store interface {
	// Service operations
	CreateService(ctx context.Context, svc *Service) error
	GetService(ctx context.Context, id uuid.UUID) (*Service, error)
	ListServices(ctx context.Context) ([]Service, error)
	UpdateServiceStatus(ctx context.Context, id uuid.UUID, status CheckStatus, lastChecked time.Time) error
	DeleteService(ctx context.Context, id uuid.UUID) error

	// Result operations
	RecordCheckResult(ctx context.Context, res *ServiceCheckResult) error
	GetLatestResults(ctx context.Context, serviceID uuid.UUID, limit int) ([]ServiceCheckResult, error)

	// Admin/Config operations
	DB() *sqlx.DB
	Close() error
}

type pgStore struct {
	db  *sqlx.DB
	rdb *redis.Client
}

func NewStore(dbConn, redisAddr string) (Store, error) {
	db, err := sqlx.Connect("postgres", dbConn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	return &pgStore{
		db:  db,
		rdb: rdb,
	}, nil
}

func (s *pgStore) DB() *sqlx.DB {
	return s.db
}

func (s *pgStore) Close() error {
	if err := s.db.Close(); err != nil {
		return err
	}
	return s.rdb.Close()
}

func (s *pgStore) CreateService(ctx context.Context, svc *Service) error {
	if svc.ID == uuid.Nil {
		svc.ID = uuid.New()
	}
	query := `INSERT INTO services (id, name, service_type, target, check_interval, timeout, retries) 
	          VALUES (:id, :name, :service_type, :target, :check_interval, :timeout, :retries)`
	_, err := s.db.NamedExecContext(ctx, query, svc)
	return err
}

func (s *pgStore) GetService(ctx context.Context, id uuid.UUID) (*Service, error) {
	var svc Service
	err := s.db.GetContext(ctx, &svc, "SELECT * FROM services WHERE id = $1", id)
	return &svc, err
}

func (s *pgStore) ListServices(ctx context.Context) ([]Service, error) {
	var services []Service
	err := s.db.SelectContext(ctx, &services, "SELECT * FROM services ORDER BY name")
	return services, err
}

func (s *pgStore) UpdateServiceStatus(ctx context.Context, id uuid.UUID, status CheckStatus, lastChecked time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE services SET last_status = $1, last_checked = $2, updated_at = NOW() WHERE id = $3", 
		status, lastChecked, id)
	
	// Also cache in Redis for realtime view
	if err == nil {
		s.rdb.Set(ctx, fmt.Sprintf("service:%s:status", id), string(status), 24*time.Hour)
	}
	
	return err
}

func (s *pgStore) DeleteService(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM services WHERE id = $1", id)
	return err
}

func (s *pgStore) RecordCheckResult(ctx context.Context, res *ServiceCheckResult) error {
	if res.ID == uuid.Nil {
		res.ID = uuid.New()
	}
	query := `INSERT INTO check_results (id, service_id, status, latency_ms, error, checked_at) 
	          VALUES (:id, :service_id, :status, :latency_ms, :error, :checked_at)`
	_, err := s.db.NamedExecContext(ctx, query, res)
	return err
}

func (s *pgStore) GetLatestResults(ctx context.Context, serviceID uuid.UUID, limit int) ([]ServiceCheckResult, error) {
	var results []ServiceCheckResult
	err := s.db.SelectContext(ctx, &results, "SELECT * FROM check_results WHERE service_id = $1 ORDER BY checked_at DESC LIMIT $2", serviceID, limit)
	return results, err
}

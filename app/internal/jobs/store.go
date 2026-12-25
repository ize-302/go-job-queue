package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("job not found")

type Job struct {
	ID        int64           `json:"id"`
	JobType   string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	Status    string          `json:"status"`
	Result    string          `json:"result,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Queue decouples job storage/delivery from business logic
type Queue interface {
	Enqueue(ctx context.Context, jobType string, payload json.RawMessage) (Job, error)
	GetByID(ctx context.Context, id int64) (Job, error)
	ClaimNext(ctx context.Context) (*Job, error)
	MarkDone(ctx context.Context, id int64, result string) error
	MarkFailed(ctx context.Context, id int64, reason string) error
}

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Enqueue(ctx context.Context, jobType string, payload json.RawMessage) (Job, error) {
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	var j Job
	err := s.pool.QueryRow(ctx, `
		INSERT INTO jobs (job_type, payload, status)
		VALUES ($1, $2, 'pending')
		RETURNING id, job_type, payload, status, result, created_at, updated_at
	`, jobType, payload).Scan(
		&j.ID, &j.JobType, &j.Payload, &j.Status, &j.Result, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return Job{}, fmt.Errorf("insert job: %w", err)
	}
	return j, nil
}

func (s *PostgresStore) GetByID(ctx context.Context, id int64) (Job, error) {
	var j Job
	err := s.pool.QueryRow(ctx, `
		SELECT id, job_type, payload, status, result, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`, id).Scan(
		&j.ID, &j.JobType, &j.Payload, &j.Status, &j.Result, &j.CreatedAt, &j.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, ErrNotFound
	}
	if err != nil {
		return Job{}, fmt.Errorf("get job %d: %w", id, err)
	}
	return j, nil
}

// ClaimNext atomically claims one pending job without blocking other workers.
func (s *PostgresStore) ClaimNext(ctx context.Context) (*Job, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var j Job
	err = tx.QueryRow(ctx, `
		SELECT id, job_type, payload, status, result, created_at, updated_at
		FROM jobs
		WHERE status = 'pending'
		ORDER BY created_at ASC
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`).Scan(
		&j.ID, &j.JobType, &j.Payload, &j.Status, &j.Result, &j.CreatedAt, &j.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("select next job: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE jobs SET status = 'processing', updated_at = NOW()
		WHERE id = $1
	`, j.ID)
	if err != nil {
		return nil, fmt.Errorf("mark processing: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit claim tx: %w", err)
	}

	j.Status = "processing"
	return &j, nil
}

func (s *PostgresStore) MarkDone(ctx context.Context, id int64, result string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE jobs SET status = 'done', result = $2, updated_at = NOW()
		WHERE id = $1
	`, id, result)
	return err
}

func (s *PostgresStore) MarkFailed(ctx context.Context, id int64, reason string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE jobs SET status = 'failed', result = $2, updated_at = NOW()
		WHERE id = $1
	`, id, reason)
	return err
}

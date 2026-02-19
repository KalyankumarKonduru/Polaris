package prediction

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// PostgresStore is a PostgreSQL-backed implementation of ObservationStore.
type PostgresStore struct {
	db   *sql.DB
	once sync.Once
}

var _ ObservationStore = (*PostgresStore)(nil)

// NewPostgresStore creates a new PostgreSQL observation store.
// The connStr is a standard libpq connection string, e.g.
// "postgres://user:pass@localhost:5432/polaris?sslmode=disable".
func NewPostgresStore(connStr string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("opening postgres connection: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("pinging postgres: %w", err)
	}
	return &PostgresStore{db: db}, nil
}

// NewPostgresStoreFromDB wraps an existing *sql.DB as an ObservationStore.
// This is useful when the caller manages the connection pool.
func NewPostgresStoreFromDB(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

// EnsureSchema creates the observations table if it does not already exist.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS observations (
	id              BIGSERIAL PRIMARY KEY,
	deployment_key  TEXT             NOT NULL,
	timestamp       TIMESTAMPTZ      NOT NULL,
	observed_value  DOUBLE PRECISION NOT NULL,
	predicted_value DOUBLE PRECISION NOT NULL DEFAULT 0,
	UNIQUE (deployment_key, timestamp)
);
CREATE INDEX IF NOT EXISTS idx_observations_key_ts
	ON observations (deployment_key, timestamp);
`
	_, err := s.db.ExecContext(ctx, ddl)
	if err != nil {
		return fmt.Errorf("creating observations table: %w", err)
	}
	return nil
}

// ensureSchema runs EnsureSchema exactly once per store instance.
func (s *PostgresStore) ensureSchema(ctx context.Context) error {
	var schemaErr error
	s.once.Do(func() {
		schemaErr = s.EnsureSchema(ctx)
	})
	return schemaErr
}

// Store saves an observation to PostgreSQL. The table is auto-created on first
// use. If a row with the same deployment_key and timestamp already exists, the
// values are updated.
func (s *PostgresStore) Store(ctx context.Context, deploymentKey string, obs Observation) error {
	if err := s.ensureSchema(ctx); err != nil {
		return err
	}

	const query = `
INSERT INTO observations (deployment_key, timestamp, observed_value, predicted_value)
VALUES ($1, $2, $3, $4)
ON CONFLICT (deployment_key, timestamp)
DO UPDATE SET observed_value  = EXCLUDED.observed_value,
              predicted_value = EXCLUDED.predicted_value
`
	_, err := s.db.ExecContext(ctx, query, deploymentKey, obs.Timestamp, obs.Value, obs.Predicted)
	if err != nil {
		return fmt.Errorf("inserting observation: %w", err)
	}
	return nil
}

// Load retrieves observations for a deployment within [from, to], ordered by
// timestamp ascending. The table is auto-created on first use.
func (s *PostgresStore) Load(ctx context.Context, deploymentKey string, from, to time.Time) ([]Observation, error) {
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}

	const query = `
SELECT timestamp, observed_value, predicted_value
FROM observations
WHERE deployment_key = $1 AND timestamp >= $2 AND timestamp <= $3
ORDER BY timestamp ASC
`
	rows, err := s.db.QueryContext(ctx, query, deploymentKey, from, to)
	if err != nil {
		return nil, fmt.Errorf("querying observations: %w", err)
	}
	defer rows.Close()

	var observations []Observation
	for rows.Next() {
		var obs Observation
		if err := rows.Scan(&obs.Timestamp, &obs.Value, &obs.Predicted); err != nil {
			return nil, fmt.Errorf("scanning observation row: %w", err)
		}
		observations = append(observations, obs)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating observation rows: %w", err)
	}
	return observations, nil
}

// Close closes the underlying database connection pool.
func (s *PostgresStore) Close() error {
	return s.db.Close()
}

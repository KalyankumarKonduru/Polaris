package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// PostgresEventStore implements EventStore backed by PostgreSQL.
type PostgresEventStore struct {
	db *sql.DB
}

// NewPostgresEventStore opens a connection to the given PostgreSQL DSN and
// returns a ready-to-use event store. Call EnsureSchema before first use.
func NewPostgresEventStore(dsn string) (*PostgresEventStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &PostgresEventStore{db: db}, nil
}

// NewPostgresEventStoreFromDB wraps an existing *sql.DB.
func NewPostgresEventStoreFromDB(db *sql.DB) *PostgresEventStore {
	return &PostgresEventStore{db: db}
}

// EnsureSchema creates the scaling_events table if it does not already exist.
func (s *PostgresEventStore) EnsureSchema(ctx context.Context) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS scaling_events (
    id               TEXT             PRIMARY KEY,
    policy_name      TEXT             NOT NULL,
    policy_namespace TEXT             NOT NULL,
    timestamp        TIMESTAMPTZ      NOT NULL,
    from_replicas    INT              NOT NULL,
    to_replicas      INT              NOT NULL,
    reason           TEXT             NOT NULL DEFAULT '',
    signal_values    JSONB,
    predicted_load   DOUBLE PRECISION,
    cost_per_hour    DOUBLE PRECISION
);`
	_, err := s.db.ExecContext(ctx, ddl)
	if err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}
	return nil
}

// RecordEvent inserts a new scaling event into the database.
func (s *PostgresEventStore) RecordEvent(ctx context.Context, event ScalingEvent) error {
	var signalValuesJSON []byte
	if event.SignalValues != nil {
		var err error
		signalValuesJSON, err = json.Marshal(event.SignalValues)
		if err != nil {
			return fmt.Errorf("marshal signal values: %w", err)
		}
	}

	const query = `
INSERT INTO scaling_events (
    id, policy_name, policy_namespace, timestamp,
    from_replicas, to_replicas, reason,
    signal_values, predicted_load, cost_per_hour
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := s.db.ExecContext(ctx, query,
		event.ID,
		event.PolicyName,
		event.PolicyNamespace,
		event.Timestamp,
		event.FromReplicas,
		event.ToReplicas,
		event.Reason,
		signalValuesJSON,
		event.PredictedLoad,
		event.CostPerHour,
	)
	if err != nil {
		return fmt.Errorf("insert scaling event: %w", err)
	}
	return nil
}

// ListEvents retrieves scaling events matching the given policy, namespace, and
// time range. Results are ordered by timestamp descending. A limit of 0 or less
// means no limit is applied.
func (s *PostgresEventStore) ListEvents(
	ctx context.Context,
	policyName, namespace string,
	from, to time.Time,
	limit int,
) ([]ScalingEvent, error) {
	var (
		clauses []string
		args    []interface{}
		idx     int
	)

	addClause := func(clause string, val interface{}) {
		idx++
		clauses = append(clauses, fmt.Sprintf(clause, idx))
		args = append(args, val)
	}

	if policyName != "" {
		addClause("policy_name = $%d", policyName)
	}
	if namespace != "" {
		addClause("policy_namespace = $%d", namespace)
	}
	if !from.IsZero() {
		addClause("timestamp >= $%d", from)
	}
	if !to.IsZero() {
		addClause("timestamp <= $%d", to)
	}

	query := "SELECT id, policy_name, policy_namespace, timestamp, from_replicas, to_replicas, reason, signal_values, predicted_load, cost_per_hour FROM scaling_events"
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY timestamp DESC"

	if limit > 0 {
		idx++
		query += fmt.Sprintf(" LIMIT $%d", idx)
		args = append(args, limit)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query scaling events: %w", err)
	}
	defer rows.Close()

	var events []ScalingEvent
	for rows.Next() {
		var (
			ev              ScalingEvent
			signalValuesRaw []byte
			predictedLoad   sql.NullFloat64
			costPerHour     sql.NullFloat64
		)
		if err := rows.Scan(
			&ev.ID,
			&ev.PolicyName,
			&ev.PolicyNamespace,
			&ev.Timestamp,
			&ev.FromReplicas,
			&ev.ToReplicas,
			&ev.Reason,
			&signalValuesRaw,
			&predictedLoad,
			&costPerHour,
		); err != nil {
			return nil, fmt.Errorf("scan scaling event: %w", err)
		}

		if signalValuesRaw != nil {
			ev.SignalValues = make(map[string]float64)
			if err := json.Unmarshal(signalValuesRaw, &ev.SignalValues); err != nil {
				return nil, fmt.Errorf("unmarshal signal values: %w", err)
			}
		}
		if predictedLoad.Valid {
			ev.PredictedLoad = &predictedLoad.Float64
		}
		if costPerHour.Valid {
			ev.CostPerHour = &costPerHour.Float64
		}

		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scaling events: %w", err)
	}
	return events, nil
}

// Close closes the underlying database connection.
func (s *PostgresEventStore) Close() error {
	return s.db.Close()
}

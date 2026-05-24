package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Message represents a chat message stored in the database.
type Message struct {
	ID        string
	SessionID string
	Role      string
	Content   string
	CreatedAt time.Time
}

// DB provides access to the PostgreSQL database via a connection pool.
type DB struct {
	pool *pgxpool.Pool
}

// New creates a new DB instance by connecting to the given database URL.
// It parses the DSN with pgxpool.ParseConfig and opens a connection pool.
func New(ctx context.Context, databaseURL string) (*DB, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	// Verify connectivity
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &DB{pool: pool}, nil
}

// Close shuts down the connection pool.
func (d *DB) Close() {
	d.pool.Close()
}

// CreateProject inserts a new project and returns its UUID.
func (d *DB) CreateProject(ctx context.Context, name, path string) (string, error) {
	var id string
	err := d.pool.QueryRow(ctx,
		`INSERT INTO projects (name, path, created_at, updated_at)
		 VALUES ($1, $2, NOW(), NOW())
		 ON CONFLICT (path) DO UPDATE SET updated_at = NOW()
		 RETURNING id`,
		name, path,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create project: %w", err)
	}
	return id, nil
}

// CreateSession inserts a new session for the given project and returns its UUID.
func (d *DB) CreateSession(ctx context.Context, projectID string) (string, error) {
	var id string
	err := d.pool.QueryRow(ctx,
		`INSERT INTO sessions (project_id, created_at, status)
		 VALUES ($1, NOW(), 'active')
		 RETURNING id`,
		projectID,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return id, nil
}

// UpdateSessionStatus updates the status of an existing session.
func (d *DB) UpdateSessionStatus(ctx context.Context, sessionID, status string) error {
	tag, err := d.pool.Exec(ctx,
		`UPDATE sessions SET status = $1 WHERE id = $2`,
		status, sessionID,
	)
	if err != nil {
		return fmt.Errorf("update session status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("session %s not found", sessionID)
	}
	return nil
}

// SaveMessage inserts a chat message into the database.
func (d *DB) SaveMessage(ctx context.Context, sessionID, role, content string) error {
	_, err := d.pool.Exec(ctx,
		`INSERT INTO messages (session_id, role, content, created_at)
		 VALUES ($1, $2, $3, NOW())`,
		sessionID, role, content,
	)
	if err != nil {
		return fmt.Errorf("save message: %w", err)
	}
	return nil
}

// GetMessages retrieves all messages for a session, ordered by creation time.
func (d *DB) GetMessages(ctx context.Context, sessionID string) ([]Message, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT id, session_id, role, content, created_at
		 FROM messages
		 WHERE session_id = $1
		 ORDER BY created_at ASC`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	return messages, nil
}

// SaveAgentStep inserts a single agent reasoning step into the database.
// actionInput is marshalled to JSON for the JSONB column.
func (d *DB) SaveAgentStep(ctx context.Context, sessionID string, stepNumber int, thought, action string, actionInput any, observation string) error {
	inputJSON, err := json.Marshal(actionInput)
	if err != nil {
		return fmt.Errorf("marshal action input: %w", err)
	}

	_, err = d.pool.Exec(ctx,
		`INSERT INTO agent_steps (session_id, step_number, thought, action, action_input, observation, created_at)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6, NOW())`,
		sessionID, stepNumber, thought, action, string(inputJSON), observation,
	)
	if err != nil {
		return fmt.Errorf("save agent step: %w", err)
	}
	return nil
}

// AgentStep represents a single agent reasoning step stored in the database.
type AgentStep struct {
	ID           string
	SessionID    string
	StepNumber   int
	Thought      string
	Action       string
	ActionInput  json.RawMessage
	Observation  string
	CreatedAt    time.Time
}

// GetSteps retrieves all agent steps for a session, ordered by step number.
func (d *DB) GetSteps(ctx context.Context, sessionID string) ([]AgentStep, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT id, session_id, step_number, thought, action, action_input, observation, created_at
		 FROM agent_steps
		 WHERE session_id = $1
		 ORDER BY step_number ASC`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("get steps: %w", err)
	}
	defer rows.Close()

	var steps []AgentStep
	for rows.Next() {
		var s AgentStep
		if err := rows.Scan(&s.ID, &s.SessionID, &s.StepNumber, &s.Thought, &s.Action, &s.ActionInput, &s.Observation, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan step: %w", err)
		}
		steps = append(steps, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate steps: %w", err)
	}
	return steps, nil
}

// Ensure pgx.ErrNoRows is available for callers to check (re-exported for convenience).
var ErrNoRows = pgx.ErrNoRows

package db

import (
	"context"
	"os"
	"testing"
)

// getTestDB returns a DB connected to the test database, or skips the test
// if TEST_DATABASE_URL is not set.
func getTestDB(t *testing.T) *DB {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping database integration tests")
	}
	ctx := context.Background()
	d, err := New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

// getTestProject creates a temporary project for testing and returns its ID.
func getTestProject(t *testing.T, d *DB) string {
	t.Helper()
	ctx := context.Background()
	id, err := d.CreateProject(ctx, "test-project", "test-project-path")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	return id
}

// getTestSession creates a temporary session for testing and returns its ID.
func getTestSession(t *testing.T, d *DB, projectID string) string {
	t.Helper()
	ctx := context.Background()
	id, err := d.CreateSession(ctx, projectID)
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	return id
}

func TestNew(t *testing.T) {
	d := getTestDB(t)
	if d == nil {
		t.Fatal("expected non-nil DB")
	}
	if d.pool == nil {
		t.Fatal("expected non-nil pool")
	}
}

func TestCreateProject(t *testing.T) {
	d := getTestDB(t)
	ctx := context.Background()

	id, err := d.CreateProject(ctx, "my-project", "/tmp/my-project")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty project ID")
	}
	t.Logf("Created project with ID: %s", id)

	// Creating with the same path should upsert (no error).
	id2, err := d.CreateProject(ctx, "my-project-renamed", "/tmp/my-project")
	if err != nil {
		t.Fatalf("CreateProject upsert failed: %v", err)
	}
	if id2 != id {
		t.Fatalf("expected same ID on upsert, got %s vs %s", id, id2)
	}
}

func TestCreateSession(t *testing.T) {
	d := getTestDB(t)
	projectID := getTestProject(t, d)
	ctx := context.Background()

	sessionID, err := d.CreateSession(ctx, projectID)
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if sessionID == "" {
		t.Fatal("expected non-empty session ID")
	}
	t.Logf("Created session with ID: %s", sessionID)
}

func TestUpdateSessionStatus(t *testing.T) {
	d := getTestDB(t)
	projectID := getTestProject(t, d)
	sessionID := getTestSession(t, d, projectID)
	ctx := context.Background()

	if err := d.UpdateSessionStatus(ctx, sessionID, "completed"); err != nil {
		t.Fatalf("UpdateSessionStatus failed: %v", err)
	}

	// Updating a non-existent session should return an error.
	err := d.UpdateSessionStatus(ctx, "00000000-0000-0000-0000-000000000000", "completed")
	if err == nil {
		t.Fatal("expected error for non-existent session")
	}
}

func TestSaveAndGetMessages(t *testing.T) {
	d := getTestDB(t)
	projectID := getTestProject(t, d)
	sessionID := getTestSession(t, d, projectID)
	ctx := context.Background()

	if err := d.SaveMessage(ctx, sessionID, "user", "Hello"); err != nil {
		t.Fatalf("SaveMessage failed: %v", err)
	}
	if err := d.SaveMessage(ctx, sessionID, "assistant", "Hi there!"); err != nil {
		t.Fatalf("SaveMessage failed: %v", err)
	}

	messages, err := d.GetMessages(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetMessages failed: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(messages))
	}
	if messages[0].Role != "user" || messages[0].Content != "Hello" {
		t.Fatalf("unexpected first message: %+v", messages[0])
	}
	if messages[1].Role != "assistant" || messages[1].Content != "Hi there!" {
		t.Fatalf("unexpected second message: %+v", messages[1])
	}
	if messages[0].SessionID != sessionID {
		t.Fatalf("expected session_id %s, got %s", sessionID, messages[0].SessionID)
	}
}

func TestGetMessagesEmpty(t *testing.T) {
	d := getTestDB(t)
	projectID := getTestProject(t, d)
	sessionID := getTestSession(t, d, projectID)
	ctx := context.Background()

	messages, err := d.GetMessages(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetMessages failed: %v", err)
	}
	if messages != nil {
		t.Fatalf("expected nil slice for empty result, got %d messages", len(messages))
	}
}

func TestSaveAgentStep(t *testing.T) {
	d := getTestDB(t)
	projectID := getTestProject(t, d)
	sessionID := getTestSession(t, d, projectID)
	ctx := context.Background()

	actionInput := map[string]any{
		"file": "main.go",
		"line": 42,
	}

	err := d.SaveAgentStep(ctx, sessionID, 1, "I need to read main.go", "read_file", actionInput, "Read 100 lines")
	if err != nil {
		t.Fatalf("SaveAgentStep failed: %v", err)
	}
}

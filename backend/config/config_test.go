package config

import "testing"

func TestDatabaseURL(t *testing.T) {
	const managed = "postgresql://example.invalid/db?sslmode=require&channel_binding=require"
	t.Setenv("DATABASE_URL", managed)
	t.Setenv("POSTGRES_PASSWORD", "")
	if databaseURL() != managed {
		t.Fatal("managed URL and connection parameters must be preserved")
	}
}

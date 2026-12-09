package config

import "testing"

func TestEnvOverridesFile(t *testing.T) {
	t.Setenv("ATLAS_DB_HOST", "env-host")
	t.Setenv("ATLAS_DB_PASSWORD", "env-pass")
	Init("development")
	c := GetConfig()
	if got := c.GetString("atlas_db.host"); got != "env-host" {
		t.Errorf("atlas_db.host = %q, want env-host", got)
	}
	if got := c.GetString("atlas_db.password"); got != "env-pass" {
		t.Errorf("atlas_db.password = %q, want env-pass", got)
	}
	if got := c.GetString("atlas_db.schema"); got != "atlas" {
		t.Errorf("atlas_db.schema = %q, want atlas (from file)", got)
	}
}

func TestEnvOnlyWithoutFile(t *testing.T) {
	t.Setenv("ATLAS_DB_HOST", "only-env")
	t.Setenv("ATLAS_DB_PORT", "5432")
	Init("no-such-config-file")
	c := GetConfig()
	if got := c.GetString("atlas_db.host"); got != "only-env" {
		t.Errorf("atlas_db.host = %q, want only-env", got)
	}
	if got := c.GetString("atlas_db.port"); got != "5432" {
		t.Errorf("atlas_db.port = %q, want 5432", got)
	}
}

package config

import "testing"

func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "")
	t.Setenv("MONGODB_DATABASE", "test")
	t.Setenv("FIREBASE_CREDENTIALS", "/tmp/test.json")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.MongoDatabase != "test" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestInvalidPort(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "70000")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid port")
	}
}

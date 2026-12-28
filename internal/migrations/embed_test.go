package migrations

import "testing"

func TestEmbeddedMigrations(t *testing.T) {
	entries, err := Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 30 {
		t.Fatalf("expected 30 migration files, got %d", len(entries))
	}
}

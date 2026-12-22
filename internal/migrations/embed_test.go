package migrations

import "testing"

func TestEmbeddedMigrations(t *testing.T) {
	entries, err := Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 10 {
		t.Fatalf("expected 10 migration files, got %d", len(entries))
	}
}

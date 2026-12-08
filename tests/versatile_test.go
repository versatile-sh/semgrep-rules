package fixture

import (
	"os"
	"testing"

	"gorm.io/gorm"
)

func TestStoreIntegration(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		// ruleid: test-skip-on-env-go
		t.Skip("DATABASE_URL not set")
	}
	dsn, ok := os.LookupEnv("CACHE_URL")
	if !ok {
		// ruleid: test-skip-on-env-go
		t.Skipf("no cache at %q", dsn)
	}
}

func TestStoreFailsClosed(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		// ok: test-skip-on-env-go
		t.Fatal("DATABASE_URL is required")
	}
	if testing.Short() {
		// ok: test-skip-on-env-go
		t.Skip("slow")
	}
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return nil
}

func TestWidgetRepository(t *testing.T) {
	db := openTestDB(t)
	// ruleid: ddl-in-tests-go
	db.Exec(`CREATE TABLE IF NOT EXISTS widgets (id bigint PRIMARY KEY, name text)`)
	// ruleid: ddl-in-tests-go
	db.Exec("alter table widgets add column color text")
	// ok: ddl-in-tests-go
	db.Exec("TRUNCATE widgets")
	// ruleid: ddl-in-tests-go
	db.Exec("BEGIN; DROP INDEX IF EXISTS widgets_name_idx")
	// ok: ddl-in-tests-go
	db.Exec("INSERT INTO widgets (id, name) VALUES (1, 'a')")
}

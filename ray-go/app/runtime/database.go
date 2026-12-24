package runtime

import (
	"context"
	"database/sql"
	"time"
)

// Proof defaults, not a production throughput/memory tuning result. Keep the
// SQLite lock wait below the readiness budget and bound the pool deliberately.
const (
	SQLiteMaxOpenConnections = 1
	SQLiteMaxIdleConnections = 1
	SQLiteBusyTimeoutMS      = 1000
	DatabaseProbeTimeout     = 2 * time.Second
)

// ProbeDatabase performs a real, read-only SQLite operation. database/sql's
// Ping alone only acquires a connection when the driver has no Pinger method;
// that cannot detect a database held under an exclusive rollback-journal lock.
func ProbeDatabase(ctx context.Context, db *sql.DB) error {
	var version int
	return db.QueryRowContext(ctx, "PRAGMA schema_version").Scan(&version)
}

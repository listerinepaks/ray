package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	sqlite "github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/driver"
	"ray/ray-go/app/runtime"
	"ray/ray-go/internal/testfixtures"
)

func openDatabase(t *testing.T, path string) *sql.DB {
	t.Helper()
	dsn, err := runtime.DatabaseDSN(path, ".")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := runtime.ProbeDatabase(ctx, db); err != nil {
		t.Fatal(err)
	}
	return db
}

func execSQL(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, statement string, args ...any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, statement, args...); err != nil {
		t.Fatal(err)
	}
}

func schema(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query("SELECT type,name,tbl_name,coalesce(sql,'') FROM sqlite_master ORDER BY type,name")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var a, b, c, d string
		if err := rows.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		result = append(result, strings.Join([]string{a, b, c, d}, "\n"))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

func title(t *testing.T, reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var value string
	if err := reader.QueryRowContext(ctx, "SELECT title FROM moments_moment WHERE id=302").Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func record(t *testing.T, fields map[string]any) {
	t.Helper()
	value, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(value))
}

func assertIntegrity(t *testing.T, db *sql.DB, originalSchema []string) {
	t.Helper()
	if !reflect.DeepEqual(originalSchema, schema(t, db)) {
		t.Fatal("legacy schema changed")
	}
	var check string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
		t.Fatalf("integrity: %s %v", check, err)
	}
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("orphaned foreign key")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteConnectionIntegrity(t *testing.T) {
	fixture := testfixtures.New(t)
	path := fixture.Copy(t)
	db := openDatabase(t, path)
	before := schema(t, db)
	settings := map[string]any{}
	for _, pragma := range []string{"foreign_keys", "busy_timeout", "journal_mode", "synchronous", "cache_size", "page_size", "read_uncommitted", "locking_mode", "wal_autocheckpoint"} {
		var value any
		if err := db.QueryRow("PRAGMA " + pragma).Scan(&value); err != nil {
			t.Fatal(err)
		}
		settings[pragma] = value
	}
	var version string
	if err := db.QueryRow("SELECT sqlite_version()").Scan(&version); err != nil {
		t.Fatal(err)
	}
	settings["sqlite_version"] = version
	record(t, settings)
	if settings["foreign_keys"] != int64(1) || settings["busy_timeout"] != int64(1000) || settings["journal_mode"] != "delete" || settings["read_uncommitted"] != int64(0) {
		t.Fatal(settings)
	}
	var unwanted int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='goravel_migrations'").Scan(&unwanted); err != nil || unwanted != 0 {
		t.Fatal("framework migration table appeared")
	}
	// A held connection demonstrates application-level pool queuing, not an
	// SQLite writer conflict. Contexts must bound waiting before a query runs.
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	start := time.Now()
	err = runtime.ProbeDatabase(ctx, db)
	cancel()
	_ = conn.Close()
	if !errors.Is(err, context.DeadlineExceeded) || db.Stats().WaitCount == 0 {
		t.Fatalf("pool waiting: %v %#v", err, db.Stats())
	}
	record(t, map[string]any{"case": "one_connection_pool_queue", "elapsed_ms": time.Since(start).Milliseconds(), "wait_count": db.Stats().WaitCount})
	assertIntegrity(t, db, before)
}

func TestSQLiteTransactions(t *testing.T) {
	fixture := testfixtures.New(t)
	for _, mode := range []string{"delete", "wal"} {
		t.Run(mode, func(t *testing.T) {
			path := fixture.Copy(t)
			a := openDatabase(t, path)
			var actual string
			// This is an explicit experiment on an owned scratch copy. Application
			// startup deliberately does not issue journal_mode or synchronous writes.
			if err := a.QueryRow("PRAGMA journal_mode=" + mode).Scan(&actual); err != nil || actual != mode {
				t.Fatalf("journal selection: %s %v", actual, err)
			}
			b := openDatabase(t, path)
			if err := b.QueryRow("PRAGMA journal_mode").Scan(&actual); err != nil || actual != mode {
				t.Fatal("journal mode not preserved on reopen")
			}
			before := schema(t, a)
			original := title(t, a)
			t.Run("writer serialization busy timeout and cancellation", func(t *testing.T) {
				tx, err := a.BeginTx(context.Background(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Rollback()
				execSQL(t, tx, "UPDATE moments_moment SET title=? WHERE id=302", "uncommitted synthetic title")
				if title(t, b) != original {
					t.Fatal("dirty read")
				}
				start := time.Now()
				_, err = b.Exec("UPDATE moments_moment SET title=? WHERE id=302", "must not persist")
				elapsed := time.Since(start)
				if !errors.Is(err, sqlite.BUSY) || elapsed < 500*time.Millisecond || elapsed > 5*time.Second {
					t.Fatalf("busy handling: %s %v", elapsed, err)
				}
				record(t, map[string]any{"case": "writer_busy", "journal": mode, "elapsed_ms": elapsed.Milliseconds()})
				ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
				start = time.Now()
				_, err = b.ExecContext(ctx, "UPDATE moments_moment SET title=? WHERE id=302", "cancelled synthetic title")
				cancel()
				// The driver's busy handler can return SQLITE_BUSY when its
				// context expires, rather than translating to context's error.
				if err == nil || ctx.Err() == nil || (!errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, sqlite.INTERRUPT) && !errors.Is(err, sqlite.BUSY)) || time.Since(start) > time.Second {
					t.Fatalf("cancellation: %s %v", time.Since(start), err)
				}
				record(t, map[string]any{"case": "writer_cancellation", "journal": mode, "elapsed_ms": time.Since(start).Milliseconds(), "sqlite_busy": errors.Is(err, sqlite.BUSY), "context_deadline": errors.Is(ctx.Err(), context.DeadlineExceeded)})
				if err := tx.Rollback(); err != nil {
					t.Fatal(err)
				}
				// Explicit new operation after contention, not an automatic partial retry.
				execSQL(t, b, "UPDATE moments_moment SET title=? WHERE id=302", original)
				if title(t, a) != original {
					t.Fatal("contention/cancel rollback failed")
				}
			})
			t.Run("reader snapshot and commit locking", func(t *testing.T) {
				reader, err := b.BeginTx(context.Background(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer reader.Rollback()
				if title(t, reader) != original {
					t.Fatal("initial reader state")
				}
				writer, err := a.BeginTx(context.Background(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer writer.Rollback()
				execSQL(t, writer, "UPDATE moments_moment SET title=? WHERE id=302", "committed synthetic title")
				start := time.Now()
				err = writer.Commit()
				if mode == "delete" {
					if !errors.Is(err, sqlite.BUSY) {
						t.Fatalf("reader should block rollback-journal commit: %v", err)
					}
					record(t, map[string]any{"case": "reader_blocks_commit", "journal": mode, "elapsed_ms": time.Since(start).Milliseconds()})
					if err := reader.Rollback(); err != nil {
						t.Fatal(err)
					}
					if title(t, a) != original {
						t.Fatal("failed COMMIT retained writes")
					}
				} else {
					if err != nil {
						t.Fatalf("WAL commit blocked by reader: %v", err)
					}
					if title(t, reader) != original {
						t.Fatal("reader snapshot changed during transaction")
					}
					var busy, frames, checkpointed int
					if err := a.QueryRow("PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &frames, &checkpointed); err != nil || busy != 1 {
						t.Fatalf("reader-pinned checkpoint: %d %v", busy, err)
					}
					info, err := os.Stat(path + "-wal")
					if err != nil || info.Size() == 0 {
						t.Fatal("WAL frames missing while reader pins snapshot")
					}
					record(t, map[string]any{"case": "reader_pins_wal_checkpoint", "busy": busy, "frames": frames, "checkpointed": checkpointed, "wal_bytes": info.Size()})
					start = time.Now()
					_, err = reader.Exec("UPDATE moments_moment SET title=? WHERE id=302", "stale snapshot write")
					if !errors.Is(err, sqlite.BUSY_SNAPSHOT) {
						t.Fatalf("stale snapshot promotion: %v", err)
					}
					record(t, map[string]any{"case": "wal_stale_snapshot", "elapsed_ms": time.Since(start).Milliseconds()})
					if err := reader.Rollback(); err != nil {
						t.Fatal(err)
					}
					if title(t, b) != "committed synthetic title" {
						t.Fatal("fresh read missed committed write")
					}
					execSQL(t, b, "UPDATE moments_moment SET title=? WHERE id=302", original)
					if err := a.QueryRow("PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &frames, &checkpointed); err != nil || busy != 0 || frames != 0 {
						t.Fatalf("unblocked checkpoint: %d %d %v", busy, frames, err)
					}
					if info, err := os.Stat(path + "-wal"); err != nil || info.Size() != 0 {
						t.Fatal("WAL was not truncated")
					}
				}
			})
			t.Run("cancelled transaction rolls back", func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				tx, err := a.BeginTx(ctx, nil)
				if err != nil {
					cancel()
					t.Fatal(err)
				}
				execSQL(t, tx, "UPDATE moments_moment SET title=? WHERE id=302", "cancelled transaction")
				cancel()
				if err := tx.Commit(); !errors.Is(err, context.Canceled) && !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("cancelled commit: %v", err)
				}
				if title(t, a) != original {
					t.Fatal("cancelled transaction left changes")
				}
			})
			assertIntegrity(t, a, before)
		})
	}
}

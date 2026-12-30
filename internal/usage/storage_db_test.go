package usage

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	dto "github.com/prometheus/client_model/go"

	"github.com/debrajrout/sutra/internal/metrics"
	"github.com/debrajrout/sutra/internal/store"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) count(s string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Count(b.buf.String(), s)
}

// A failed storage measurement is counted. A successful one, and one skipped because
// another server is measuring, are not (#130).
func TestStorageMeasurementErrorsDB(t *testing.T) {
	base := os.Getenv("SUTRA_TEST_DB")
	if base == "" {
		t.Skip("SUTRA_TEST_DB not set")
	}
	ctx := t.Context()
	const name = "sutra_test_storage_metrics"
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(context.Background())
	for _, q := range []string{`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`, `CREATE DATABASE ` + name} {
		if _, err := admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(ctx, base+" dbname="+name, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureNamespace(ctx, "storage-metrics"); err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	failures := func() float64 {
		t.Helper()
		var m dto.Metric
		if err := metrics.StorageMeasurementErrors.Write(&m); err != nil {
			t.Fatal(err)
		}
		return m.Counter.GetValue()
	}
	const checked, failed = "storage measurement checked", "storage measurement failed"
	// run starts the loop and waits until it has logged msg twice, so at least one whole
	// pass happened under the current conditions.
	run := func(msg string) {
		t.Helper()
		var out lockedBuffer
		loopCtx, stop := context.WithCancel(ctx)
		stopped := make(chan struct{})
		go func() {
			defer close(stopped)
			RunStorage(loopCtx, db, 10*time.Millisecond, slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug})))
		}()
		defer func() { stop(); <-stopped }()
		for deadline := time.Now().Add(15 * time.Second); out.count(msg) < 2; time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("did not log %q twice", msg)
			}
		}
	}
	measured := func() (at time.Time) {
		t.Helper()
		if err := db.Pool.QueryRow(ctx, `SELECT coalesce(max(measured_at), 'epoch') FROM namespace_storage`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}

	before := failures()
	run(checked)
	last := measured()
	if got := failures() - before; got != 0 || last.Unix() == 0 {
		t.Fatalf("after successful passes: %v failures, measured at %v", got, last)
	}

	// Another server holds the measurement lock (store.storageLock).
	other, err := db.Pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Exec(ctx, `SELECT pg_advisory_lock(7233008)`); err != nil {
		t.Fatal(err)
	}
	run(checked)
	if got := failures() - before; got != 0 {
		t.Fatalf("a skipped measurement counted as %v failures", got)
	}
	if at := measured(); !at.Equal(last) {
		t.Fatalf("measured at %v while another server held the lock", at)
	}
	if _, err := other.Exec(ctx, `SELECT pg_advisory_unlock(7233008)`); err != nil {
		t.Fatal(err)
	}
	other.Release()

	exec(`ALTER TABLE closed_run_storage RENAME TO closed_run_storage_away`)
	run(failed)
	if got := failures() - before; got < 2 {
		t.Fatalf("failed measurements counted as %v, want at least 2", got)
	}
	if at := measured(); !at.Equal(last) {
		t.Fatalf("a failed measurement moved measured_at from %v to %v", last, at)
	}
}

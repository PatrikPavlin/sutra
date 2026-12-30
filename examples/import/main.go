// Run the worker, start an import, then kill and restart the worker.
// See README.md for the two terminal commands.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	sutra "github.com/debrajrout/sutra/sdk"
)

const queue = "csv-import"

//go:embed rows.csv
var input string

func Import(ctx sutra.Context, _ struct{}) (int, error) {
	return sutra.ExecuteActivity[int](ctx, "ImportRows", struct{}{}, sutra.ActivityOptions{
		HeartbeatTimeout: 3 * time.Second,
		RetryPolicy:      &sutra.RetryPolicy{InitialInterval: 500 * time.Millisecond, MaxAttempts: 5},
	}).Get(ctx)
}

func ImportRows(ctx context.Context, _ struct{}) (int, error) {
	rows, err := readRows(strings.NewReader(input))
	if err != nil {
		return 0, err
	}
	info := sutra.GetActivityInfo(ctx)
	if !filepath.IsLocal(info.RunID) || filepath.Base(info.RunID) != info.RunID {
		return 0, fmt.Errorf("invalid run ID")
	}
	dir := filepath.Join("imported", info.RunID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, err
	}

	done := 0
	sutra.HeartbeatDetails(ctx, &done)
	log.Printf("attempt %d: checkpoint %d, output %s", info.Attempt, done, dir)
	for ; done < len(rows); done++ {
		select {
		case <-ctx.Done():
			return done, ctx.Err()
		case <-time.After(750 * time.Millisecond): // leave time to kill the worker
		}
		if err := writeRow(dir, done+1, rows[done]); err != nil {
			return done, err
		}
		sutra.RecordHeartbeat(ctx, done+1)
		log.Printf("row %d/%d", done+1, len(rows))
	}
	return done, nil
}

func readRows(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)
	if _, err := reader.Read(); err != nil { // header sets the column count
		return nil, err
	}
	return reader.ReadAll()
}

// A retry replaces the same numbered file, even if the worker died mid-write.
func writeRow(dir string, number int, row []string) error {
	var buf bytes.Buffer
	if err := csv.NewWriter(&buf).WriteAll([][]string{row}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, fmt.Sprintf("%03d.csv", number)), buf.Bytes(), 0644)
}

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "worker" && os.Args[1] != "start") {
		log.Fatal("usage: go run . worker | start")
	}
	url := os.Getenv("SUTRA_URL")
	if url == "" {
		url = "http://localhost:7233"
	}
	key := os.Getenv("SUTRA_API_KEY")
	if key == "" && url == "http://localhost:7233" {
		key = "sutra_local_dev_admin_key"
	}
	if key == "" {
		log.Fatal("set SUTRA_API_KEY for your server")
	}
	c, err := sutra.NewClient(sutra.ClientOptions{URL: url, APIKey: key})
	if err != nil {
		log.Fatal(err)
	}
	if os.Args[1] == "worker" {
		w := sutra.NewWorker(c, queue, sutra.WorkerOptions{})
		sutra.RegisterWorkflow(w, "Import", Import)
		sutra.RegisterActivity(w, "ImportRows", ImportRows)
		log.Printf("worker PID %d", os.Getpid())
		w.Run(sutra.InterruptCh())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	id := fmt.Sprintf("import-%d", time.Now().UnixNano())
	run, err := c.StartWorkflow(ctx, sutra.StartOptions{ID: id, Queue: queue}, "Import", struct{}{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("started", run.ID, run.RunID)
	var count int
	if err := run.Get(ctx, &count); err != nil {
		log.Fatal(err)
	}
	fmt.Println("imported", count, "rows")
}

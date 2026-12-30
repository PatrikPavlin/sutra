package main

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadRows(t *testing.T) {
	rows, err := readRows(strings.NewReader("item,quantity\n\"Paper, A4\",3\nPen,9\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || !slices.Equal(rows[0], []string{"Paper, A4", "3"}) || !slices.Equal(rows[1], []string{"Pen", "9"}) {
		t.Fatalf("unexpected data rows: %q", rows)
	}
}

func TestReadRowsRejectsMissingColumn(t *testing.T) {
	_, err := readRows(strings.NewReader("item,quantity\nPen\n"))
	if !errors.Is(err, csv.ErrFieldCount) {
		t.Fatalf("got %v, want a field count error", err)
	}
}

func TestWriteRowAfterRetry(t *testing.T) {
	dir := t.TempDir()
	row := []string{`Binder, 2"`, "5"}
	// The second attempt repeats row 1. Row 2 has the same contents.
	for _, n := range []int{1, 1, 2} {
		if err := writeRow(dir, n, row); err != nil {
			t.Fatal(err)
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d files, want 2", len(files))
	}
	for _, name := range []string{"001.csv", "002.csv"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || !slices.Equal(rows[0], row) {
			t.Fatalf("%s contains %q, want one copy of %q", name, rows, row)
		}
	}
}

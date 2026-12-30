package engine

import (
	"fmt"
	"testing"
	"time"

	"github.com/debrajrout/sutra/internal/store"
	"github.com/debrajrout/sutra/sdk/api"
)

func TestBackfillTimes(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	from := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	start, end := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	// Daily at 09:00 in Kolkata (03:30 UTC). The schedule's own start/end do not limit a backfill.
	spec := api.ScheduleSpec{Cron: "0 9 * * *", Timezone: "Asia/Kolkata", StartAt: &start, EndAt: &end}
	got, err := backfillTimes(spec, created, from, to, 100)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2026-11-02T03:30:00Z", "2026-11-03T03:30:00Z", "2026-11-04T03:30:00Z", "2026-11-05T03:30:00Z"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i].Format(time.RFC3339) != want[i] {
			t.Fatalf("got %v", got)
		}
	}
	// The range is inclusive at both ends.
	at := time.Date(2026, 11, 2, 3, 30, 0, 0, time.UTC)
	if got, _ := backfillTimes(spec, created, at, at, 10); len(got) != 1 {
		t.Fatalf("inclusive range: %v", got)
	}
	// limit+1 is returned so callers can tell "too many".
	every := api.ScheduleSpec{Interval: api.Duration(time.Minute)}
	if got, _ := backfillTimes(every, created, from, from.Add(24*time.Hour), 5); len(got) != 6 {
		t.Fatalf("limit: %d", len(got))
	}
}

// Interval backfills use the schedule's own fire grid (start_at, or created when
// there is no start_at), before or after the anchor, so they match normal fires.
func TestBackfillIntervalFires(t *testing.T) {
	day := func(h, m, s int) time.Time { return time.Date(2026, 11, 4, h, m, s, 0, time.UTC) }
	start := day(0, 0, 0)
	cases := []struct {
		name     string
		spec     api.ScheduleSpec
		created  time.Time
		from, to time.Time
		want     []string
	}{
		{"start_at anchor, created off-grid", api.ScheduleSpec{Interval: api.Duration(15 * time.Minute), StartAt: &start},
			day(0, 7, 30), day(0, 0, 0), day(1, 0, 0),
			[]string{"2026-11-04T00:00:00Z", "2026-11-04T00:15:00Z", "2026-11-04T00:30:00Z", "2026-11-04T00:45:00Z", "2026-11-04T01:00:00Z"}},
		{"range ends before the anchor", api.ScheduleSpec{Interval: api.Duration(15 * time.Minute), StartAt: &start},
			day(0, 7, 30), day(0, 0, 0).AddDate(0, 0, -1).Add(22 * time.Hour), day(0, 0, 0).AddDate(0, 0, -1).Add(23 * time.Hour),
			[]string{"2026-11-03T22:00:00Z", "2026-11-03T22:15:00Z", "2026-11-03T22:30:00Z", "2026-11-03T22:45:00Z", "2026-11-03T23:00:00Z"}},
		{"range crosses the anchor", api.ScheduleSpec{Interval: api.Duration(15 * time.Minute), StartAt: &start},
			day(0, 7, 30), day(0, 0, 0).AddDate(0, 0, -1).Add(23*time.Hour + 50*time.Minute), day(0, 20, 0),
			[]string{"2026-11-04T00:00:00Z", "2026-11-04T00:15:00Z"}},
		{"no start_at uses created", api.ScheduleSpec{Interval: api.Duration(15 * time.Minute)},
			day(0, 7, 30), day(0, 0, 0), day(0, 45, 0),
			[]string{"2026-11-04T00:07:30Z", "2026-11-04T00:22:30Z", "2026-11-04T00:37:30Z"}},
	}
	for _, tc := range cases {
		got, err := backfillTimes(tc.spec, tc.created, tc.from, tc.to, 100)
		if err != nil {
			t.Fatal(err)
		}
		var gs []string
		for _, g := range got {
			gs = append(gs, g.Format(time.RFC3339))
		}
		if fmt.Sprint(gs) != fmt.Sprint(tc.want) {
			t.Fatalf("interval backfill %s: got %v, want %v", tc.name, gs, tc.want)
		}
	}
}

func TestValidateBackfill(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	ok := api.BackfillRequest{StartAt: now.Add(-time.Hour), EndAt: now}
	if err := validateBackfill(&ok, now); err != nil || ok.MaxConcurrent != 1 || ok.SkipExisting == nil || !*ok.SkipExisting {
		t.Fatalf("defaults: %+v %v", ok, err)
	}
	for _, r := range []api.BackfillRequest{
		{EndAt: now},
		{StartAt: now, EndAt: now.Add(-time.Minute)},
		{StartAt: now.Add(-time.Hour), EndAt: now.Add(time.Minute)},
		{StartAt: now.Add(-time.Hour), EndAt: now, MaxConcurrent: 101},
		{StartAt: now.Add(-time.Hour), EndAt: now, MaxConcurrent: -1},
	} {
		if err := validateBackfill(&r, now); err == nil {
			t.Fatalf("accepted %+v", r)
		}
	}
}

func TestTimeoutError(t *testing.T) {
	d := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	ms := int64(1500)
	run := &store.RunRow{Deadline: &d, ExecutionDeadline: &d, RunTimeoutMS: &ms}
	if e := timeoutError(run); e.Type != "WorkflowExecutionTimeout" || !e.NonRetryable {
		t.Fatalf("execution deadline first: %+v", e)
	}
	later := d.Add(time.Hour)
	run.ExecutionDeadline = &later
	if e := timeoutError(run); e.Type != "WorkflowRunTimeout" || e.Message != "run passed its run timeout of 1.5s" {
		t.Fatalf("run timeout: %+v", e)
	}
}

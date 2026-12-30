package engine

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/debrajrout/sutra/internal/store"
	"github.com/debrajrout/sutra/sdk/api"
)

// overdueRun starts a workflow, as a child of parent if one is given, and moves its
// deadline to `late` before now.
func overdueRun(t *testing.T, e *Engine, id, key string, parent uuid.UUID, policy string, late time.Duration) uuid.UUID {
	t.Helper()
	if _, err := e.StartWorkflow(t.Context(), "tenant", api.StartWorkflowRequest{WorkflowID: id, WorkflowType: "W", Queue: "q",
		ConcurrencyKey: key, RunTimeout: api.Duration(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	var run uuid.UUID
	if err := e.DB.Pool.QueryRow(t.Context(), `UPDATE runs SET deadline = now() - make_interval(secs => $2),
		parent_run_id = nullif($3, '00000000-0000-0000-0000-000000000000'::uuid), parent_seq = CASE WHEN $3 <> '00000000-0000-0000-0000-000000000000'::uuid THEN 1 END,
		parent_close_policy = nullif($4, '') WHERE workflow_id = $1 RETURNING run_id`, id, late.Seconds(), parent, policy).Scan(&run); err != nil {
		t.Fatal(err)
	}
	return run
}

func wantClosedOnce(t *testing.T, e *Engine, run uuid.UUID, status, event string) {
	t.Helper()
	var got string
	if err := e.DB.Pool.QueryRow(t.Context(), `SELECT status FROM runs WHERE run_id = $1`, run).Scan(&got); err != nil {
		t.Fatal(err)
	}
	rows, err := e.DB.Pool.Query(t.Context(), `SELECT type FROM run_events WHERE run_id = $1 AND type = ANY($2) ORDER BY id`, run,
		[]string{api.EventWorkflowTimedOut, api.EventWorkflowTerminated, api.EventWorkflowCanceled})
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var events []string
	for rows.Next() {
		var typ string
		if err := rows.Scan(&typ); err != nil {
			t.Fatal(err)
		}
		events = append(events, typ)
	}
	if got != status || !slices.Equal(events, []string{event}) {
		t.Fatalf("status %s with closing events %v, want %s with one %s", got, events, status, event)
	}
}

// A parent and its child that are both overdue are handled in one batch, the most overdue first.
func TestDeadlinesOfParentAndChildTogetherDB(t *testing.T) {
	for _, tc := range []struct {
		name, policy          string
		parentLate, childLate time.Duration
		timedOut              int
		status, event         string // of the child
	}{
		{"parent first", api.ParentCloseTerminate, 2 * time.Second, time.Second, 1, api.StatusTerminated, api.EventWorkflowTerminated},
		{"parent first, abandon", api.ParentCloseAbandon, 2 * time.Second, time.Second, 2, api.StatusTimedOut, api.EventWorkflowTimedOut},
		{"child first", api.ParentCloseTerminate, time.Second, 2 * time.Second, 2, api.StatusTimedOut, api.EventWorkflowTimedOut},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := openScheduleTestEngine(t)
			parent := overdueRun(t, e, "parent", "", uuid.Nil, "", tc.parentLate)
			child := overdueRun(t, e, "child", "", parent, tc.policy, tc.childLate)
			n, err := e.FireDeadlines(t.Context(), 100)
			if err != nil {
				t.Fatal(err)
			}
			if n != tc.timedOut {
				t.Errorf("%d runs timed out, want %d", n, tc.timedOut)
			}
			wantClosedOnce(t, e, parent, api.StatusTimedOut, api.EventWorkflowTimedOut)
			wantClosedOnce(t, e, child, tc.status, tc.event)
		})
	}
}

// Closing the first run starts the queued second one, which is overdue too. Its slot must
// go to the third.
func TestDeadlinesOfConcurrencyGroupTogetherDB(t *testing.T) {
	e := openScheduleTestEngine(t)
	if err := e.DB.InTx(t.Context(), func(tx *store.Tx) error { return tx.UpsertGroup(t.Context(), "tenant", "key", 1) }); err != nil {
		t.Fatal(err)
	}
	first := overdueRun(t, e, "first", "key", uuid.Nil, "", 2*time.Second)
	second := overdueRun(t, e, "second", "key", uuid.Nil, "", time.Second)
	third := overdueRun(t, e, "third", "key", uuid.Nil, "", -time.Hour)
	if n, err := e.FireDeadlines(t.Context(), 100); err != nil || n != 2 {
		t.Fatalf("%d runs timed out, want 2: %v", n, err)
	}
	wantClosedOnce(t, e, first, api.StatusTimedOut, api.EventWorkflowTimedOut)
	wantClosedOnce(t, e, second, api.StatusTimedOut, api.EventWorkflowTimedOut)
	var status string
	if err := e.DB.Pool.QueryRow(t.Context(), `SELECT status FROM runs WHERE run_id = $1`, third).Scan(&status); err != nil || status != api.StatusRunning {
		t.Fatalf("the third run is %s, want RUNNING: %v", status, err)
	}
}

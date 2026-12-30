package metrics

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/debrajrout/sutra/internal/store"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

type testGaugeSource struct {
	pass int
}

func (db *testGaugeSource) Gauges(context.Context) (*store.GaugeSnapshot, error) {
	db.pass++
	return &store.GaugeSnapshot{StorageAge: 7200, Queues: []store.QueueGauge{
		{NS: "test", Queue: "q", Kind: "activity", Ready: db.pass},
	}}, nil
}

func (*testGaugeSource) LimitGauges(context.Context) ([]store.LimitGauge, error) {
	return nil, nil
}

func (db *testGaugeSource) HotTableStats(ctx context.Context) ([]store.TableStat, error) {
	switch db.pass {
	case 2:
		return nil, errors.New("stats unavailable")
	case 4, 5:
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return nil, nil
}

func metricValue(t *testing.T, metric prometheus.Metric) float64 {
	t.Helper()
	var m dto.Metric
	if err := metric.Write(&m); err != nil {
		t.Fatal(err)
	}
	if m.Gauge != nil {
		return m.Gauge.GetValue()
	}
	return m.Counter.GetValue()
}

func TestCollectorRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		db := &testGaugeSource{}
		const interval = 15 * time.Second
		before := metricValue(t, dbMetricsRefreshFailures)
		check := func(last time.Time, failures, ready float64) {
			t.Helper()
			synctest.Wait()
			if got := metricValue(t, dbMetricsLastSuccess); got != float64(last.Unix()) {
				t.Errorf("last success = %v, want %v", got, last.Unix())
			}
			if got := metricValue(t, dbMetricsRefreshFailures) - before; got != failures {
				t.Errorf("failures = %v, want %v", got, failures)
			}
			if got := metricValue(t, QueueReady.WithLabelValues("test", "q", "activity")); got != ready {
				t.Errorf("ready tasks = %v, want %v", got, ready)
			}
		}

		go RunCollector(ctx, db, interval, time.Hour, slog.New(slog.DiscardHandler))
		first := time.Now()
		check(first, 0, 1)

		// The last query fails. Keep the previous queue depth as well as its timestamp.
		time.Sleep(interval)
		check(first, 1, 1)

		time.Sleep(interval)
		last := time.Now()
		check(last, 1, 3)

		// A query timeout counts, but canceling the next pass at shutdown does not.
		time.Sleep(2 * interval)
		check(last, 2, 3)
		if db.pass != 5 {
			t.Fatalf("expected the fifth refresh to be in progress, got pass %d", db.pass)
		}
		cancel()
		check(last, 2, 3)
	})
}

func TestStorageAgeOnlyWhenMeasuring(t *testing.T) {
	for _, tc := range []struct {
		interval time.Duration
		want     float64
	}{{time.Hour, 7200}, {0, 0}} { // 0 switches measuring off, so nothing is overdue
		if err := collect(t.Context(), &testGaugeSource{}, tc.interval > 0); err != nil {
			t.Fatal(err)
		}
		if got := metricValue(t, StorageMeasurementAge); got != tc.want {
			t.Errorf("interval %v: age = %v, want %v", tc.interval, got, tc.want)
		}
	}
}

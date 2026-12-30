"""Offline audit checks with synthetic rows. No Docker calls."""
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import monitor


class AuditTest(unittest.TestCase):
    def test_reconcile(self):
        with tempfile.TemporaryDirectory() as d:
            starts = Path(d) / 'starts.tsv'
            starts.write_text(''.join(f'ha-{i:06d}\t{monitor.UUID(int=i)}\t0\t5\n' for i in range(1, 18001)))
            runs = '\n'.join(f'ha-{i:06d}|{monitor.UUID(int=i)}|COMPLETED' for i in range(1, 18001))
            for name, records, steps in [
                ('pass', runs, '54000|3'),
                ('missing', runs.split('\n', 1)[1], '54000|3'),
                ('duplicate', runs.replace('ha-000002', 'ha-000001'), '54000|3'),
                ('wrong run', runs.replace(str(monitor.UUID(int=1)), str(monitor.UUID(int=3))), '54000|3'),
                ('stuck', runs.replace('COMPLETED', 'RUNNING', 1), '54000|3'),
                ('missing step', runs, '53999|3'),
            ]:
                with self.subTest(name=name), patch.object(monitor, 'starts', starts), \
                     patch.object(monitor, 'db', 'standby'), patch.object(monitor, 'event') as event, \
                     patch.object(monitor, 'database_rows', return_value=(r.split('|') for r in records.splitlines())), \
                     patch.object(monitor, 'past_events', return_value=[dict(event='resumed', gap=2.5)]*2), \
                     patch.object(monitor, 'sql', return_value=steps):
                    if name == 'pass':
                        monitor.audit()
                        self.assertEqual(event.call_args.args[0], 'passed')
                        self.assertEqual(event.call_args.kwargs['monitor_restarts'], 2)
                        self.assertEqual(event.call_args.kwargs['unmonitored_seconds'], 5)
                    else:
                        with self.assertRaises(RuntimeError):
                            monitor.audit()

    def test_no_promotion_with_primary_running(self):
        with patch.object(monitor, 'sample', return_value=(20, 15, 5)), \
             patch.object(monitor, 'sql', return_value='sync') as sql, \
             patch.object(monitor, 'event'), \
             patch.object(monitor, 'compose', side_effect=['', 'primary\nstandby']):
            with self.assertRaisesRegex(RuntimeError, 'primary still running'):
                monitor.fault('primary')
            self.assertEqual(sql.call_count, 1)

    def test_endurance(self):
        schedule = monitor.schedule_for(172800)
        self.assertEqual(len(schedule), 9)
        self.assertEqual(schedule[4], (86400, 'primary'))
        self.assertEqual(monitor.slot('ha-1728000', 1728000), 1727999)
        with self.assertRaises(ValueError):
            monitor.slot('ha-1728001', 1728000)
        with self.assertRaises(ValueError):
            monitor.schedule_for(999)

    def test_release(self):
        schedule = monitor.schedule_for(7200)
        self.assertEqual(schedule, sorted(schedule))
        self.assertEqual([at for at, service in schedule if service == 'primary'], [3600])
        self.assertLess(schedule[-1][0], 7200-300)

    def test_sample_counts_only_new_runs(self):
        a, b = str(monitor.UUID(int=7)), str(monitor.UUID(int=9))
        usage = monitor.shutil._ntuple_diskusage(0, 0, 50*1024**3)
        with patch.object(monitor, 'counted', 0), patch.object(monitor, 'counted_to', str(monitor.UUID(int=0))), \
             patch.object(monitor, 'event'), patch.object(monitor.shutil, 'disk_usage', return_value=usage), \
             patch.object(monitor, 'compose', return_value=f'fs 1 1 {40*1024**2} 1% /'), \
             patch.object(monitor, 'sql', side_effect=[f'90|{a}|100|6|0|1000', f'50|{b}|60|7|1|1000']) as sql:
            self.assertEqual(monitor.sample(), (100, 94, 6))
            self.assertEqual(monitor.sample(), (150, 142, 7))
            self.assertIn(a, sql.call_args.args[0])

    def recover(self, rows, running, standby_in_recovery='t', elapsed=1000, tail=''):
        """Resume an 1800-second trial from these events. Return remaining work, commands and events."""
        commands, events = [], []
        def compose(*args):
            commands.append(args)
            if args[0] == 'kill':
                running.remove(args[-1])
            return '\n'.join(running) if args[0] == 'ps' else ''
        def sql(query, service=None):
            return {'select pg_is_in_recovery()': standby_in_recovery, 'select pg_promote(true, 20)': 't'}.get(query, '1')
        with tempfile.TemporaryDirectory() as d:
            (Path(d)/'events.jsonl').write_text(''.join(json.dumps(row)+'\n' for row in rows)+tail)
            with patch.object(monitor, 'out', Path(d)), patch.object(monitor, 't0', monitor.time.time()-elapsed), \
                 patch.object(monitor, 'db', 'primary'), patch.object(monitor, 'compose', compose), \
                 patch.object(monitor, 'sql', sql), \
                 patch.object(monitor, 'event', lambda name, **v: events.append((name, v))):
                left = monitor.recover(monitor.schedule_for(1800))
                return left, commands, events, monitor.db

    ALL = ['primary', 'standby', 'driver', 'worker-a', 'worker-b', 'sutra-1', 'sutra-2', 'sutra-3']

    def rows(self, *names):
        rows = [dict(event='sample', elapsed=100)]
        for at, name in names:
            rows += [dict(event='interrupt', elapsed=at, service=name)]
        return rows

    def test_resume_between_interruptions(self):
        left, commands, events, db = self.recover(self.rows((180, 'worker-a')), list(self.ALL), tail='{"event": "sam')
        self.assertEqual([name for _, name in left], ['sutra-2', 'primary', 'worker-b', 'sutra-3'])
        self.assertEqual([c[0] for c in commands], ['ps'])
        self.assertEqual(events[0][0], 'resumed')
        self.assertAlmostEqual(events[0][1]['gap'], 820, delta=2)
        self.assertEqual(db, 'primary')

    def test_resume_restarts_an_interrupted_service(self):
        running = [s for s in self.ALL if s != 'worker-a']
        left, commands, events, _ = self.recover(self.rows((180, 'worker-a')), running)
        self.assertIn(('start', 'worker-a'), commands)
        self.assertEqual(events[-1], ('restarted', dict(service='worker-a')))
        self.assertEqual(len(left), 4)

    def test_resume_around_the_promotion(self):
        rows = self.rows((180, 'worker-a'), (360, 'sutra-2'), (600, 'primary'))
        down = [s for s in self.ALL if s != 'primary']
        for name, running, recovery, promoted, killed in [
            ('killed before the primary went down', list(self.ALL), 't', True, True),
            ('killed before the promotion', list(down), 't', True, False),
            ('killed after the promotion', list(down), 'f', False, False),
        ]:
            with self.subTest(name=name):
                left, commands, events, db = self.recover(rows, running, recovery)
                self.assertEqual(db, 'standby')
                self.assertEqual('promoted' in [e[0] for e in events], promoted)
                self.assertEqual('kill' in [c[0] for c in commands], killed)
                self.assertNotIn(('start', 'primary'), commands)
                self.assertEqual([name for _, name in left], ['worker-b', 'sutra-3'])

    def test_resume_refuses_a_run_it_cannot_continue(self):
        for reason, rows, running in [
            ('already ended', [dict(event='passed', elapsed=1801)], list(self.ALL)),
            ('load driver stopped', self.rows(), [s for s in self.ALL if s != 'driver']),
            ('do not match', self.rows((180, 'sutra-3')), list(self.ALL)),
        ]:
            with self.subTest(reason=reason), self.assertRaisesRegex(RuntimeError, reason):
                self.recover(rows, running)

    def test_failover_survives_a_slow_query(self):
        slow = subprocess.TimeoutExpired('psql', 40)
        with patch.object(monitor, 'compose', return_value='standby'), patch.object(monitor, 'check'), \
             patch.object(monitor.time, 'sleep'), patch.object(monitor, 'db', 'primary'), \
             patch.object(monitor, 'event') as event, \
             patch.object(monitor, 'sql', side_effect=['t', 't', slow, '0', '3']):
            # The primary went down ten minutes ago, while there was no monitor.
            monitor.promote(monitor.time.time()-600)
            self.assertEqual([c.args[0] for c in event.call_args_list], ['promoted', 'new_work_completed'])
            self.assertEqual(monitor.db, 'standby')

    def test_all_servers_behind_load_balancer(self):
        conf = (Path(monitor.__file__).parent / 'nginx.conf').read_text()
        for i in (1, 2, 3):
            self.assertIn(f'server sutra-{i}:7233', conf)

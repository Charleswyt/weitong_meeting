import sqlite3
import tempfile
import unittest
from pathlib import Path

from backfill_meeting_ends import backfill


class MeetingEndBackfillTest(unittest.TestCase):
    def test_only_matching_stop_events_are_applied_once(self):
        with tempfile.TemporaryDirectory() as tmp:
            business, ocean, rooms = [Path(tmp) / name for name in ("app.db", "ocean.db", "rooms.db")]
            with sqlite3.connect(business) as db:
                db.executescript("""
                    CREATE TABLE meeting_appointment (
                        id INTEGER PRIMARY KEY, status TEXT, deleted_at TEXT, ended_at TEXT,
                        third_party_meeting_id TEXT, third_party_meeting_number TEXT);
                    INSERT INTO meeting_appointment VALUES
                        (1,'ended',NULL,NULL,'ocean-room','123'),
                        (2,'ended',NULL,NULL,'456','456'),
                        (3,'ended',NULL,NULL,'reused-number','123'),
                        (4,'ended',NULL,'2026-01-01T00:00:00Z','ocean-room','123'),
                        (5,'cancelled',NULL,NULL,'456','456'),
                        (6,'ended','deleted',NULL,'456','456'),
                        (7,'ended',NULL,NULL,'ocean-room','other-number');
                """)
            with sqlite3.connect(ocean) as db:
                db.executescript("""
                    CREATE TABLE conference_meetings (meeting_id TEXT, meeting_number TEXT, status TEXT, stopped_at INTEGER);
                    INSERT INTO conference_meetings VALUES ('ocean-room','123','ended',3600);
                """)
            with sqlite3.connect(rooms) as db:
                db.executescript("""
                    CREATE TABLE rooms (id TEXT, ended REAL);
                    INSERT INTO rooms VALUES ('456',7200.25);
                """)
            self.assertEqual(backfill(business, ocean, rooms), {"ocean": 1, "sinosat": 1})
            self.assertEqual(backfill(business, ocean, rooms), {"ocean": 0, "sinosat": 0})
            with sqlite3.connect(business) as db:
                actual = [r[0] for r in db.execute("SELECT ended_at FROM meeting_appointment ORDER BY id")]
            self.assertEqual(actual, [
                "1970-01-01T01:00:00Z", "1970-01-01T02:00:00Z", None,
                "2026-01-01T00:00:00Z", None, None, None,
            ])

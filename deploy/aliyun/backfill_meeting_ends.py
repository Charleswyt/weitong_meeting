"""Fill missing actual end times from the local Ocean or Sinosat media ledger."""
import argparse
import sqlite3
from pathlib import Path


def backfill(business_db, ocean_db=None, rooms_db=None):
    sources = []
    if ocean_db:
        sources.append((ocean_db, "ocean", """
            SELECT meeting_id AS id, meeting_number AS number, stopped_at AS stopped
            FROM ocean.conference_meetings WHERE status='ended' AND stopped_at>0
        """))
    if rooms_db:
        sources.append((rooms_db, "sinosat", """
            SELECT id, id AS number, ended AS stopped FROM sinosat.rooms WHERE ended>0
        """))
    counts = {}
    db = sqlite3.connect(business_db.resolve().as_uri() + "?mode=rw", uri=True, timeout=10)
    try:
        for path, alias, _ in sources:
            db.execute(f"ATTACH DATABASE ? AS {alias}", (path.resolve().as_uri() + "?mode=ro",))
        with db:
            for _, alias, query in sources:
                db.execute(f"""
                    WITH ends AS ({query})
                    UPDATE meeting_appointment
                    SET ENDED_AT = (
                        SELECT strftime('%Y-%m-%dT%H:%M:%SZ', stopped, 'unixepoch') FROM ends
                        WHERE id=meeting_appointment.THIRD_PARTY_MEETING_ID
                          AND number=meeting_appointment.THIRD_PARTY_MEETING_NUMBER
                    )
                    WHERE STATUS='ended' AND DELETED_AT IS NULL AND ENDED_AT IS NULL
                      AND EXISTS (SELECT 1 FROM ends WHERE id=meeting_appointment.THIRD_PARTY_MEETING_ID
                                  AND number=meeting_appointment.THIRD_PARTY_MEETING_NUMBER
                                  AND strftime('%Y', stopped, 'unixepoch') IS NOT NULL)
                """)
                counts[alias] = db.execute("SELECT changes()").fetchone()[0]
        return counts
    finally:
        db.close()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--business-db", type=Path, required=True)
    parser.add_argument("--ocean-db", type=Path)
    parser.add_argument("--rooms-db", type=Path)
    args = parser.parse_args()
    if not (args.ocean_db or args.rooms_db):
        parser.error("at least one media database is required")
    print(backfill(args.business_db, args.ocean_db, args.rooms_db))

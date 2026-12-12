"""Check the reader without running containers."""

import json
from pathlib import Path
import tempfile
import unittest

import read


class SummaryRead(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        folder = Path(tmp.name)
        read.prepare(folder)
        self.doc = {
            "schema": "backbar.monitor.api/1",
            "served_at": "2026-12-06T21:47:23Z",
            "snapshot": {
                "id": read.SNAPSHOT,
                "freshness": {"state": "stale", "age_seconds": 100,
                              "generated_at": read.GENERATED, "stale_after_seconds": 90},
            },
            "data": json.loads((folder / "current" / "summary.json").read_bytes()),
        }

    def reply(self, code=200):
        return (json.dumps(self.doc) + f"\nHTTP {code}").encode()

    def test_matches_committed_summary(self):
        self.assertIn("stale", read.check(self.reply(), False))

    def test_stale_between_whole_seconds(self):
        # The exact cutoff and 1 ms later have identical published timestamps.
        self.doc["served_at"] = "2026-12-06T21:47:13Z"
        fresh = self.doc["snapshot"]["freshness"]
        fresh.update(state="fresh", age_seconds=90)
        with self.assertRaises(ValueError):
            read.check(self.reply(), False)
        fresh["state"] = "stale"
        self.assertIn("stale", read.check(self.reply(), False))
        self.doc["served_at"] = "2026-12-06T21:47:12Z"
        with self.assertRaises(ValueError):
            read.check(self.reply(), False)
        fresh["age_seconds"] = 89
        with self.assertRaises(ValueError):
            read.check(self.reply(), False)

    def test_changed_payload(self):
        self.doc["data"]["kind"] = "different"
        with self.assertRaises(ValueError):
            read.check(self.reply(), False)

    def test_reply_contract(self):
        for field, value in (("state", "fresh"), ("age_seconds", 500),
                             ("stale_after_seconds", 30)):
            with self.subTest(field=field):
                field_map = self.doc["snapshot"]["freshness"]
                old = field_map[field]
                field_map[field] = value
                with self.assertRaises(ValueError):
                    read.check(self.reply(), False)
                field_map[field] = old
        with self.assertRaises(ValueError):
            read.check(self.reply(502), False)
        self.doc["schema"] = "backbar.monitor.api/2"
        with self.assertRaises(ValueError):
            read.check(self.reply(), False)

    def test_empty_input_is_a_separate_result(self):
        with self.assertRaises(ValueError):
            read.check(self.reply(), True)
        self.doc["snapshot"] = {"id": None, "freshness": {"state": "unavailable", "age_seconds": None}}
        self.doc["data"] = None
        self.assertIn("unavailable", read.check(self.reply(), True))
        with self.assertRaises(ValueError):
            read.check(self.reply(), False)


if __name__ == "__main__":
    unittest.main()

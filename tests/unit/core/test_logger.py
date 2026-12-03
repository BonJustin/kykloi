"""
Unit tests for kykloi.core.logger.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import logging
import tempfile
import unittest
from pathlib import Path

from kykloi.core.logger import (
    AnsiColorFormatter,
    HalfPruningFileHandler,
    PlainFileFormatter,
    get_logger,
    setup_logging,
    timed_step,
)


class TestLoggerSubsystem(unittest.TestCase):
    """Test suite for ANSI color formatting, plain file formatting, pruning handler, and timed steps."""

    def test_ansi_color_formatter(self):
        formatter = AnsiColorFormatter()
        record = logging.LogRecord(
            name="kykloi.core.test",
            level=logging.INFO,
            pathname=__file__,
            lineno=20,
            msg="Hello %s",
            args=("World",),
            exc_info=None,
        )
        formatted = formatter.format(record)
        self.assertIn("Hello World", formatted)
        self.assertIn("[core.test]", formatted)
        self.assertIn("\033[32mINFO ", formatted)

    def test_plain_file_formatter(self):
        formatter = PlainFileFormatter()
        record = logging.LogRecord(
            name="kykloi.storage",
            level=logging.WARNING,
            pathname=__file__,
            lineno=35,
            msg="Disk warning",
            args=(),
            exc_info=None,
        )
        formatted = formatter.format(record)
        self.assertIn("Disk warning", formatted)
        self.assertIn("WARNING ", formatted)
        self.assertIn("kykloi.storage", formatted)

    def test_half_pruning_file_handler(self):
        with tempfile.TemporaryDirectory() as tmp_dir:
            log_path = Path(tmp_dir) / "test.log"
            # Small max_bytes to trigger pruning quickly
            max_bytes = 200
            handler = HalfPruningFileHandler(
                log_path, max_bytes=max_bytes, prune_ratio=0.5
            )
            handler.setFormatter(PlainFileFormatter())
            logger = logging.getLogger("test_prune")
            logger.setLevel(logging.INFO)
            logger.addHandler(handler)

            # Write enough entries to breach threshold
            for i in range(20):
                logger.info(f"Log entry number {i:03d} with extra padding text")

            handler.close()
            logger.removeHandler(handler)

            # Check that file exists and pruning message was inserted
            content = log_path.read_text(encoding="utf-8")
            self.assertIn("--- [KYKLOI LOG PRUNED:", content)
            self.assertIn("Log entry number 019", content)

    def test_timed_step_success(self):
        logger = logging.getLogger("test_timing")
        logger.setLevel(logging.INFO)
        records = []

        class MemoryHandler(logging.Handler):
            def emit(self, record):
                records.append(record.getMessage())

        handler = MemoryHandler()
        logger.addHandler(handler)
        try:
            with timed_step(logger, "fast_operation"):
                pass
            self.assertEqual(len(records), 2)
            self.assertIn("STARTED: fast_operation", records[0])
            self.assertIn("FINISHED: fast_operation", records[1])
        finally:
            logger.removeHandler(handler)

    def test_timed_step_failure(self):
        logger = logging.getLogger("test_timing_fail")
        logger.setLevel(logging.INFO)
        records = []

        class MemoryHandler(logging.Handler):
            def emit(self, record):
                records.append(record.getMessage())

        handler = MemoryHandler()
        logger.addHandler(handler)
        try:
            with self.assertRaises(ValueError):
                with timed_step(logger, "failing_operation"):
                    raise ValueError("Operation failed intentionally")
            self.assertEqual(len(records), 2)
            self.assertIn("STARTED: failing_operation", records[0])
            self.assertIn("FAILED: failing_operation", records[1])
        finally:
            logger.removeHandler(handler)

    def test_setup_logging_and_get_logger(self):
        with tempfile.TemporaryDirectory() as tmp_dir:
            log_file = Path(tmp_dir) / "kykloi.log"
            try:
                logger = setup_logging(
                    subsystem="unit_test",
                    verbose=True,
                    log_file=log_file,
                    enable_console=False,
                )
                self.assertEqual(logger.name, "kykloi.unit_test")
                child = get_logger("child")
                self.assertEqual(child.name, "kykloi.child")
            finally:
                root_logger = logging.getLogger("kykloi")
                for handler in list(root_logger.handlers):
                    handler.close()
                    root_logger.removeHandler(handler)


if __name__ == "__main__":
    unittest.main()

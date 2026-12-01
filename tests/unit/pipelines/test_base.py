"""
Unit tests for kykloi.pipelines.base module.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest
from pathlib import Path
from typing import Any, Dict, Optional

from kykloi.pipelines.base import BasePipeline, PipelineResult
from kykloi.storage.db import VaultDB


class TestBasePipelineAndResult(unittest.TestCase):
    """Test suite for BasePipeline abstract contract and PipelineResult dataclass."""

    def test_pipeline_result_dataclass_defaults_and_fields(self):
        """Verifies PipelineResult initialization, default error field, and attribute values."""
        res_ok = PipelineResult(
            pipeline_name="html",
            success=True,
            artifacts_built=25,
            duration_ms=142.5,
        )
        self.assertEqual(res_ok.pipeline_name, "html")
        self.assertTrue(res_ok.success)
        self.assertEqual(res_ok.artifacts_built, 25)
        self.assertEqual(res_ok.duration_ms, 142.5)
        self.assertIsNone(res_ok.error)

        res_err = PipelineResult(
            pipeline_name="pdf",
            success=False,
            artifacts_built=0,
            duration_ms=45.0,
            error="LaTeX compilation failed",
        )
        self.assertEqual(res_err.pipeline_name, "pdf")
        self.assertFalse(res_err.success)
        self.assertEqual(res_err.artifacts_built, 0)
        self.assertEqual(res_err.duration_ms, 45.0)
        self.assertEqual(res_err.error, "LaTeX compilation failed")

    def test_base_pipeline_cannot_be_instantiated_directly(self):
        """Verifies abstract BasePipeline raises TypeError when instantiated directly."""
        with self.assertRaises(TypeError):
            BasePipeline()  # type: ignore[abstract]

    def test_incomplete_subclass_cannot_be_instantiated(self):
        """Verifies subclasses omitting abstract properties or methods raise TypeError."""

        class IncompletePipeline(BasePipeline):
            @property
            def name(self) -> str:
                return "incomplete"

            # Missing description, build, clean

        with self.assertRaises(TypeError):
            IncompletePipeline()  # type: ignore[abstract]

    def test_concrete_pipeline_implementation(self):
        """Verifies fully implemented concrete subclass instantiates and executes contract methods."""

        class ConcreteTestPipeline(BasePipeline):
            @property
            def name(self) -> str:
                return "test-pipe"

            @property
            def description(self) -> str:
                return "Test Pipeline Implementation"

            def build(
                self,
                content_dir: Path,
                dist_dir: Path,
                db: VaultDB,
                config: Dict[str, Any],
                dry_run: bool = False,
                clean: bool = False,
                passphrase: Optional[str] = None,
                log_file: Optional[Path] = None,
                **kwargs: Any,
            ) -> PipelineResult:
                return PipelineResult(
                    pipeline_name=self.name,
                    success=True,
                    artifacts_built=1,
                    duration_ms=5.0,
                )

            def clean(self, dist_dir: Path) -> None:
                pass

        instance = ConcreteTestPipeline()
        self.assertEqual(instance.name, "test-pipe")
        self.assertEqual(instance.description, "Test Pipeline Implementation")

        result = instance.build(
            content_dir=Path("/tmp/content"),
            dist_dir=Path("/tmp/dist"),
            db=None,  # type: ignore
            config={},
        )
        self.assertIsInstance(result, PipelineResult)
        self.assertEqual(result.pipeline_name, "test-pipe")
        self.assertTrue(result.success)


if __name__ == "__main__":
    unittest.main()

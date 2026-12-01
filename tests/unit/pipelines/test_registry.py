"""
Unit tests for kykloi.pipelines registry and discovery.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest
from pathlib import Path
from typing import Any, Dict, Optional

import kykloi.pipelines as pipelines_module
from kykloi.pipelines import (
    BasePipeline,
    PipelineResult,
    get_pipeline,
    list_pipelines,
    register_pipeline,
)
from kykloi.storage.db import VaultDB


class MockPipeline(BasePipeline):
    """Mock pipeline implementation for registry tests."""

    def __init__(self, pipeline_name: str = "epub", desc: str = "Mock EPUB Pipeline"):
        self._name = pipeline_name
        self._description = desc

    @property
    def name(self) -> str:
        return self._name

    @property
    def description(self) -> str:
        return self._description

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
            duration_ms=10.0,
        )

    def clean(self, dist_dir: Path) -> None:
        pass


class TestPipelineRegistry(unittest.TestCase):
    """Test suite for pipeline registration, discovery, and lookup."""

    def setUp(self):
        # Snapshot registry state to avoid cross-test pollution
        self._orig_pipelines = dict(pipelines_module._PIPELINES)
        self._orig_initialized = pipelines_module._INITIALIZED

    def tearDown(self):
        pipelines_module._PIPELINES.clear()
        pipelines_module._PIPELINES.update(self._orig_pipelines)
        pipelines_module._INITIALIZED = self._orig_initialized

    def test_default_html_pipeline_registered(self):
        """Verifies default HTML SSG pipeline is automatically registered and discoverable."""
        pipeline = get_pipeline("html")
        self.assertIsNotNone(
            pipeline, "Expected default 'html' pipeline to be registered"
        )
        assert pipeline is not None
        self.assertIsInstance(pipeline, BasePipeline)
        self.assertEqual(pipeline.name, "html")

        # Case-insensitive resolution
        self.assertIs(get_pipeline("HTML"), pipeline)
        self.assertIs(get_pipeline("Html"), pipeline)

        # Listed in catalog
        catalog = list_pipelines()
        self.assertIn("html", catalog)
        self.assertIs(catalog["html"], pipeline)

    def test_custom_pipeline_registration(self):
        """Verifies custom BasePipeline subclasses can be registered and retrieved."""
        mock_pipe = MockPipeline(pipeline_name="epub", desc="Custom EPUB Publisher")
        register_pipeline(mock_pipe)

        retrieved = get_pipeline("epub")
        self.assertIs(retrieved, mock_pipe)

        # Case-insensitivity
        self.assertIs(get_pipeline("EPUB"), mock_pipe)
        self.assertIs(get_pipeline("Epub"), mock_pipe)

        # Present in list_pipelines
        catalog = list_pipelines()
        self.assertIn("epub", catalog)
        self.assertIs(catalog["epub"], mock_pipe)

    def test_get_nonexistent_pipeline_returns_none(self):
        """Verifies querying an unregistered pipeline slug returns None."""
        self.assertIsNone(get_pipeline("nonexistent_format"))
        self.assertIsNone(get_pipeline(""))

    def test_list_pipelines_returns_isolated_dict(self):
        """Verifies mutating the dictionary returned by list_pipelines does not affect internal state."""
        catalog = list_pipelines()
        catalog["corrupted_entry"] = None  # type: ignore

        fresh_catalog = list_pipelines()
        self.assertNotIn("corrupted_entry", fresh_catalog)


if __name__ == "__main__":
    unittest.main()

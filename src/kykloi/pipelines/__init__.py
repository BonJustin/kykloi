"""
kykloi.pipelines - Multi-pipeline publishing framework and pipeline registry.
Part of Project Kykloi.
"""

from typing import Dict, Optional

from .base import BasePipeline, PipelineResult

_PIPELINES: Dict[str, BasePipeline] = {}
_INITIALIZED = False


def register_pipeline(pipeline: BasePipeline) -> None:
    """Registers an instantiated pipeline with the registry."""
    _PIPELINES[pipeline.name.lower()] = pipeline


def _ensure_default_pipelines():
    global _INITIALIZED
    if not _INITIALIZED:
        _INITIALIZED = True
        try:
            from .html_ssg.pipeline import HtmlSSGPipeline

            register_pipeline(HtmlSSGPipeline())
        except ImportError:
            pass


def get_pipeline(name: str) -> Optional[BasePipeline]:
    """Retrieves a registered pipeline by slug identifier."""
    _ensure_default_pipelines()
    return _PIPELINES.get(name.lower())


def list_pipelines() -> Dict[str, BasePipeline]:
    """Returns a dictionary of all registered pipelines keyed by name."""
    _ensure_default_pipelines()
    return dict(_PIPELINES)


__all__ = [
    "BasePipeline",
    "PipelineResult",
    "register_pipeline",
    "get_pipeline",
    "list_pipelines",
]

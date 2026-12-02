"""TypedDicts for summary.json, written by hand. The fields of Summary, Result
and Cause are checked against schema/summary.schema.json by the wrapper tests
(test_types_match_the_schema_field_names): change them in the same change as
the schema."""
from __future__ import annotations

from typing import Any, TypedDict


class _CauseFields(TypedDict):
    id: str
    tier: str
    title: str
    kinds: list[str]
    consequences: list[str]
    selector: str
    boxes: dict[str, Any]
    delta: dict[str, float]
    kb: str | None
    evidence: dict[str, Any]
    score: float | None
    count: int
    instances: list[str]


# The optional keys sit in a total=False subclass rather than NotRequired:
# typing.NotRequired is Python 3.11+ and the package supports 3.10, and this
# keeps Cause.__optional_keys__ and typing.get_type_hints right at runtime.
class Cause(_CauseFields, total=False):
    kbDetail: dict[str, str]
    blockedBy: list[str]


class Result(TypedDict, total=False):
    host: dict[str, str]
    page: dict[str, str]
    baseline: dict[str, str]
    engine: dict[str, str]
    status: str
    viewport: dict[str, float]
    warnings: list[str]
    stats: dict[str, float]
    shots: dict[str, Any]
    findings: str
    causes: list[Cause]
    intent: list[dict[str, Any]]
    blocked: dict[str, list[str]]
    dynamic: dict[str, list[str]]
    audit: dict[str, Any]


# The functional form, because the key "$schema" is not a Python identifier.
Summary = TypedDict("Summary", {
    "$schema": str,
    "tool": dict[str, str],
    "generated": str,
    "job": dict[str, Any],
    "hosts": list[dict[str, Any]],
    "skipped": list[dict[str, str]],
    "pages": list[dict[str, Any]],
    "results": list[Result],
}, total=False)


class _WarningEventFields(TypedDict):
    ts: str
    type: str  # "warning"
    message: str


class WarningEvent(_WarningEventFields, total=False):
    """The ``warning`` progress event (progress/1.json): a warning, hint or
    skip note the human output prints. on_progress receives it with the other
    events."""
    engine: str
    page: str  # the page's slug

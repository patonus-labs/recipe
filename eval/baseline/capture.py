#!/usr/bin/env python3
"""Capture the pinned recipe-scrapers baseline.

Reads a JSONL case list on --cases and writes one JSON object per case to
--out. The implementation set for each scraper class is captured before the
first instantiation because recipe-scrapers installs plugin wrappers by
mutating the class during __init__.
"""
from __future__ import annotations

import argparse
import dataclasses
import hashlib
import importlib.metadata
import json
import math
import re
import sys
import time
import traceback
import warnings
from pathlib import Path
from typing import Any

from recipe_scrapers import SCRAPERS, scrape_html
from recipe_scrapers._factory import SchemaScraperFactory
from recipe_scrapers._utils import get_abstract_methods

METHODS = get_abstract_methods()
_SETTINGS = None
_OG_RE = re.compile(r"^og:", re.I)
_IMPLEMENTED_CACHE: dict[type, dict[str, dict[str, Any]]] = {}


def jsonable(value: Any) -> Any:
    if dataclasses.is_dataclass(value):
        return jsonable(dataclasses.asdict(value))
    if isinstance(value, dict):
        return {str(k): jsonable(v) for k, v in value.items()}
    if isinstance(value, (list, tuple, set)):
        return [jsonable(v) for v in value]
    if isinstance(value, float) and not math.isfinite(value):
        return None
    if isinstance(value, (str, int, float, bool)) or value is None:
        return value
    return str(value)


def implemented_for(cls: type) -> dict[str, dict[str, Any]]:
    cached = _IMPLEMENTED_CACHE.get(cls)
    if cached is not None:
        return cached

    result: dict[str, dict[str, Any]] = {}
    for name in METHODS:
        defining = None
        for base in cls.__mro__:
            if name in base.__dict__:
                defining = base
                break
        abstract = defining is None or defining.__name__ == "AbstractScraper"
        result[name] = {
            "implemented": not abstract,
            "implemented_by": None if abstract else defining.__qualname__,
        }
    _IMPLEMENTED_CACHE[cls] = result
    return result


def expected_fields(path: Path) -> dict[str, Any]:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except Exception:
        return {}


def same_value(actual: Any, expected: Any) -> bool:
    return jsonable(actual) == jsonable(expected)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--cases", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--meta", default="")
    parser.add_argument("--limit", type=int, default=0)
    parser.add_argument("--progress-every", type=int, default=100)
    args = parser.parse_args()

    global _SETTINGS
    try:
        from recipe_scrapers.settings import settings

        _SETTINGS = {
            "best_image_selection": bool(settings.BEST_IMAGE_SELECTION),
            "suppress_exceptions": bool(settings.SUPPRESS_EXCEPTIONS),
            "plugins": [p.__name__ for p in settings.PLUGINS],
        }
    except Exception:
        _SETTINGS = {}

    cases = [
        json.loads(line)
        for line in Path(args.cases).read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]
    if args.limit:
        cases = cases[: args.limit]

    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    started = time.time()
    written = 0

    with out_path.open("w", encoding="utf-8") as out:
        for index, case in enumerate(cases, 1):
            host = case["host"]
            html_path = Path(case["html_path"])
            expected_path = Path(case["expected_path"])
            url = case.get("url") or host
            expected = expected_fields(expected_path)

            record: dict[str, Any] = {
                "case_id": case["id"],
                "host": host,
                "url": url,
                "html_path": str(html_path),
                "expected_path": str(expected_path),
                "html_sha256": hashlib.sha256(html_path.read_bytes()).hexdigest(),
                "expected": expected,
                "settings": _SETTINGS,
                "fields": {},
            }

            html = html_path.read_text(encoding="utf-8")
            cls = SCRAPERS.get(host)
            supported_only = cls is not None
            if cls is None:
                cls = SchemaScraperFactory.SchemaScraper
            implementation = implemented_for(cls)
            record["python_class"] = f"{cls.__module__}.{cls.__qualname__}"
            record["supported_only"] = supported_only

            scraper = None
            top_error = None
            with warnings.catch_warnings(record=True) as caught:
                warnings.simplefilter("always")
                try:
                    scraper = scrape_html(
                        html=html,
                        org_url=url,
                        online=False,
                        supported_only=supported_only,
                    )
                except Exception as exc:
                    top_error = {
                        "type": type(exc).__name__,
                        "message": str(exc),
                        "traceback": traceback.format_exc(limit=3),
                    }

                if scraper is not None:
                    soup = getattr(scraper, "soup", None)
                    record["schema_present"] = bool(
                        getattr(getattr(scraper, "schema", None), "data", None)
                    )
                    record["schema_format"] = getattr(
                        getattr(scraper, "schema", None), "format", None
                    )
                    record["opengraph_present"] = bool(
                        soup
                        and soup.find(
                            "meta",
                            attrs={
                                "property": lambda v: bool(v and _OG_RE.match(v)),
                            },
                        )
                    )
                    record["best_image_selection"] = bool(
                        getattr(scraper, "best_image_selection", False)
                    )

                    for name in METHODS:
                        info = implementation.get(
                            name, {"implemented": False, "implemented_by": None}
                        )
                        field: dict[str, Any] = {
                            "implemented": info["implemented"],
                            "implemented_by": info["implemented_by"],
                            "value": None,
                            "error": None,
                            "duration_ms": 0.0,
                        }
                        before = time.perf_counter()
                        try:
                            value = getattr(scraper, name)()
                            field["value"] = jsonable(value)
                        except Exception as exc:
                            field["error"] = {
                                "type": type(exc).__name__,
                                "message": str(exc),
                            }
                            field["runtime_not_implemented"] = isinstance(
                                exc, NotImplementedError
                            )
                        field["duration_ms"] = round(
                            (time.perf_counter() - before) * 1000, 4
                        )
                        if name in expected:
                            field["expected_match"] = same_value(
                                field["value"], expected[name]
                            )
                        record["fields"][name] = field
                else:
                    for name in METHODS:
                        info = implementation.get(
                            name, {"implemented": False, "implemented_by": None}
                        )
                        record["fields"][name] = {
                            "implemented": info["implemented"],
                            "implemented_by": info["implemented_by"],
                            "value": None,
                            "error": {
                                "type": (
                                    top_error["type"] if top_error else "Unknown"
                                ),
                                "message": (
                                    top_error["message"] if top_error else ""
                                ),
                            },
                            "duration_ms": 0.0,
                        }

                if caught:
                    record["warnings"] = [
                        {
                            "method": None,
                            "category": w.category.__name__,
                            "message": str(w.message),
                        }
                        for w in caught
                    ]
                if top_error is not None:
                    record["error"] = top_error

            out.write(json.dumps(record, ensure_ascii=False, sort_keys=True))
            out.write("\n")
            out.flush()
            written += 1
            if args.progress_every and index % args.progress_every == 0:
                print(
                    f"captured {index}/{len(cases)} cases "
                    f"({time.time() - started:.1f}s)",
                    file=sys.stderr,
                    flush=True,
                )

    summary = {
        "cases": written,
        "seconds": round(time.time() - started, 3),
        "python": sys.version.split()[0],
        "library": importlib.metadata.version("recipe-scrapers"),
        "settings": _SETTINGS,
    }
    if args.meta:
        meta_path = Path(args.meta)
        meta_path.parent.mkdir(parents=True, exist_ok=True)
        meta_path.write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")
    print(json.dumps(summary, sort_keys=True), file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

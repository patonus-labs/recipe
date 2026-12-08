#!/usr/bin/env python3
"""Generate the initial site manifest from the pinned upstream package."""
from __future__ import annotations

import argparse
import json
from pathlib import Path

from recipe_scrapers import SCRAPERS
from recipe_scrapers._abstract import AbstractScraper
from recipe_scrapers._utils import get_abstract_methods


def implemented_fields(cls: type) -> list[str]:
    fields = []
    for name in get_abstract_methods():
        defining = None
        for base in cls.__mro__:
            if name in base.__dict__:
                defining = base
                break
        if defining is not None and defining is not AbstractScraper:
            fields.append(name)
    return sorted(fields)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--corpus", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--repo", default="hhursev/recipe-scrapers")
    parser.add_argument("--version", default="15.14.0")
    parser.add_argument("--commit", default="1146a5788f5ee0419569f129ca64f116edce49af")
    args = parser.parse_args()

    corpus = Path(args.corpus)
    test_data = corpus / "tests" / "test_data"
    by_class: dict[type, dict] = {}
    for host, cls in SCRAPERS.items():
        entry = by_class.setdefault(
            cls,
            {
                "hosts": [],
                "python_class": cls.__name__,
                "python_module": cls.__module__,
                "fixtures": [],
                "status": "not_started",
                "implemented_fields": implemented_fields(cls),
            },
        )
        entry["hosts"].append(host)
        host_dir = test_data / host
        if host_dir.is_dir():
            for path in sorted(host_dir.glob("*.testhtml")):
                if path.with_suffix(".json").is_file():
                    entry["fixtures"].append(str(path.relative_to(corpus)))

    sites = []
    for entry in by_class.values():
        entry["hosts"].sort()
        entry["fixtures"].sort()
        sites.append(entry)
    sites.sort(key=lambda s: (s["python_class"], s["hosts"]))

    manifest = {
        "upstream": {"repo": args.repo, "commit": args.commit, "version": args.version},
        "sites": sites,
    }
    out = Path(args.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(manifest, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"wrote {len(sites)} sites covering {len(SCRAPERS)} hosts to {out}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Attach site Go files to their metadata fragments.

The generator only links a site scraper when the fragment has go_file set. This
keeps agent-created files from being silently omitted.
"""
from __future__ import annotations

import json
import re
from pathlib import Path


def snake(name: str) -> str:
    return re.sub(r"([a-z0-9])([A-Z])", r"\1_\2", name).lower()


def main() -> int:
    root = Path(__file__).resolve().parent.parent
    updated = 0
    missing = 0
    for fragment_path in sorted((root / "sites.d").glob("*.json")):
        fragment = json.loads(fragment_path.read_text(encoding="utf-8"))
        class_name = fragment.get("python_class", "")
        relative = fragment.get("go_file", "")
        had_file = bool(relative)
        target = root / relative if relative else root / "internal" / "sites" / f"{snake(class_name)}.go"
        if not relative:
            relative = f"internal/sites/{snake(class_name)}.go"
            target = root / relative
        if target.exists():
            if fragment.get("go_file") != relative:
                fragment["go_file"] = relative
                fragment_path.write_text(
                    json.dumps(fragment, indent=2, ensure_ascii=False) + "\n",
                    encoding="utf-8",
                )
                updated += 1
        elif had_file:
            missing += 1
            print(f"missing site file for {class_name}: {relative}")
    print(f"updated {updated} fragments")
    return 1 if missing else 0


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Summarise the difference between two Stalwart management schemas.

Usage: schema_diff.py OLD.json NEW.json  -> Markdown on stdout.
Lists, per top-level section (objects, schemas, fields, forms, enums, lists),
the entries that were added, removed or changed.
"""
import json
import sys


def main(old_path: str, new_path: str) -> None:
    with open(old_path) as f:
        old = json.load(f)
    with open(new_path) as f:
        new = json.load(f)

    lines = []
    for section in sorted(set(old) | set(new)):
        a, b = old.get(section, {}), new.get(section, {})
        if a == b or not isinstance(a, dict) or not isinstance(b, dict):
            continue
        added = sorted(set(b) - set(a))
        removed = sorted(set(a) - set(b))
        changed = sorted(k for k in set(a) & set(b) if a[k] != b[k])
        lines.append(f"### {section}: +{len(added)} -{len(removed)} ~{len(changed)}")
        for label, names in (("added", added), ("removed", removed), ("changed", changed)):
            if names:
                lines.append(f"- {label}: " + ", ".join(f"`{n}`" for n in names))
        lines.append("")

    print("\n".join(lines) if lines else "No schema differences.")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2])

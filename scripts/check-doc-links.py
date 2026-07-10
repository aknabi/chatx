
#!/usr/bin/env python3
from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[1]
failures = []

for doc in root.rglob("*.md"):
    if any(part in {".git", "dist"} for part in doc.parts):
        continue
    text = doc.read_text(encoding="utf-8")
    for target in re.findall(r"\[[^\]]+\]\(([^)]+)\)", text):
        if "://" in target or target.startswith("#") or target.startswith("mailto:"):
            continue
        path = target.split("#", 1)[0]
        if not path:
            continue
        resolved = (doc.parent / path).resolve()
        if not resolved.exists():
            failures.append(f"{doc.relative_to(root)} -> {target}")

if failures:
    print("Broken documentation links:")
    for failure in failures:
        print(f"  {failure}")
    sys.exit(1)

print("Documentation links OK")

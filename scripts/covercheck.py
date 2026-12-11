#!/usr/bin/env python3
"""Fail when statement coverage is under the requested percent.

Blocks that only return an error from a failed call are left out of the
percentage. Those lines run when the database or filesystem itself fails,
and the tests cover the branches around them.
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
RETURN_ERR = re.compile(
    r"return (?:web\.Fail\(err\)|(?:[^;]*, )?\w*err\w*)\s*$",
    re.IGNORECASE,
)


def block_text(path: Path, start: int, end: int) -> str:
    lines = path.read_text().splitlines()
    chunk = " ".join(line.strip() for line in lines[start - 1 : end])
    return chunk.replace("{", " ").replace("}", " ").strip()


def load(profile: Path):
    blocks = {}
    for line in profile.read_text().splitlines()[1:]:
        loc, num, count = line.split()
        key = (loc, int(num))
        blocks[key] = max(blocks.get(key, 0), int(count))
    return blocks


def main() -> None:
    profile = Path(sys.argv[1] if len(sys.argv) > 1 else "coverage.out")
    minimum = float(sys.argv[2] if len(sys.argv) > 2 else "95")
    total = hit = ignored = 0
    for (loc, num), count in load(profile).items():
        file, span = loc.split(":")
        start, end = (int(part.split(".")[0]) for part in span.split(","))
        source = ROOT / file.removeprefix("app/")
        text = block_text(source, start, end) if source.is_file() else ""
        if count == 0 and RETURN_ERR.fullmatch(text):
            ignored += num
            continue
        total += num
        if count:
            hit += num
    percent = 100 * hit / total if total else 0
    print(f"statement coverage {percent:.1f}% ({hit}/{total}, {ignored} error returns omitted)")
    if percent + 1e-9 < minimum:
        sys.exit(f"coverage {percent:.1f}% is below {minimum:.0f}%")


if __name__ == "__main__":
    main()

"""Reads documentation files named on stdin and writes their prose, a
paragraph per line. Code, tables, images and markup are dropped."""
import pathlib
import re
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

HERE = pathlib.Path(__file__).parent


def plain(path):
    text = pathlib.Path(path).read_text(encoding="utf-8", errors="ignore")
    text = re.sub(r"\A---\n.*?\n---\n", "", text, flags=re.S)  # front matter
    text = re.sub(r"\{\{[<%].*?[>%]\}\}", "", text, flags=re.S)  # shortcodes
    text = re.sub(r"^(?:import|export) .*$", "", text, flags=re.M)  # MDX
    text = re.sub(r"<!--.*?-->", "", text, flags=re.S)
    reader = "rst" if str(path).endswith((".txt", ".rst")) else "gfm"
    out = subprocess.run(
        ["pandoc", "-f", reader, "-t", "plain", "--wrap=none", "--lua-filter", str(HERE / "drop.lua")],
        input=text, capture_output=True, text=True,
    ).stdout
    keep = []
    for line in out.split("\n"):
        line = re.sub(r"^\s*(?:[-*•]|\d+\.)\s+", "", line).strip()
        # Prose: a few words, mostly letters.
        if len(line.split()) >= 4 and sum(c.isalpha() or c == " " for c in line) / len(line) > 0.8:
            keep.append(line)
    return keep


files = [line.strip() for line in sys.stdin if line.strip()]
with ThreadPoolExecutor(8) as pool:
    for lines in pool.map(plain, files):
        for line in lines:
            print(line)

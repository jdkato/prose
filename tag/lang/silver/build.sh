#!/usr/bin/env bash
# Writes the English model's second training set: documentation, tokenized by
# prose and tagged by spaCy's en_core_web_trf. The treebank English is trained
# on holds little technical writing, and the tagger read its verbs as nouns
# ("The service at port listens"); a larger model's tags for a few million
# words of it teach the small one. See ../MODELS.md.
#
# Usage: SRC=/path/to/checkouts OUT=/path/to/silver tag/lang/silver/build.sh
#
# Needs pandoc, and a Python with spacy and en_core_web_trf 3.8.0 (PYTHON).
# Only sources whose license allows redistribution of what is derived from
# them are listed. ../build.sh trains English on OUT/en-train.conllu when
# SILVER names OUT.
set -euo pipefail

cd "$(dirname "$0")/../../.."
SRC=${SRC:-$HOME/prose-silver/src}
OUT=${OUT:-$HOME/prose-silver}
PYTHON=${PYTHON:-python3}
HERE=tag/lang/silver

# name | repository | commit | license | file suffix | directories
TABLE='
kubernetes|kubernetes/website|81c1bdff7c7b8331d03409611e70fb252e3aceff|CC BY 4.0|.md|content/en/docs
rust-book|rust-lang/book|c976903459e37407cfa6964530ea3469957b3549|MIT or Apache-2.0|.md|src
django|django/django|06ab068c2e7f8d30f77f34f0d1359158a1920935|BSD-3-Clause|.txt|docs
docker|docker/docs|ae91be2d2cd902a4a4abb0513c7d53b022475437|Apache-2.0|.md|content
prometheus|prometheus/docs|a3b8f4859b5b03b570a4fe494c7a039930c35e6c|Apache-2.0|.md|docs
react|reactjs/react.dev|3d9862bce9612a3aefb110d6e1f623e907e8bce2|CC BY 4.0|.md|src/content/learn src/content/reference
vue|vuejs/docs|f66b5825d64a722ea6abc6eaae9974aa09c0c109|CC BY 4.0|.md|src/guide src/api src/tutorial src/glossary src/style-guide
'

mkdir -p "$SRC" "$OUT"
: >"$OUT/paragraphs.txt"
while IFS='|' read -r name repo sha _ suffix dirs; do
  [ -z "$name" ] && continue
  if [ ! -d "$SRC/$name" ]; then
    git init -q "$SRC/$name"
    git -C "$SRC/$name" fetch -q --depth 1 "https://github.com/$repo" "$sha"
    git -C "$SRC/$name" checkout -q FETCH_HEAD
  fi
  echo "== $name"
  read -ra parts <<<"$dirs"
  for dir in "${parts[@]}"; do
    find "$SRC/$name/$dir" -name "*$suffix"
  done | LC_ALL=C sort | "$PYTHON" "$HERE/extract.py" >>"$OUT/paragraphs.txt"
done <<<"$TABLE"

go run ./cmd/silver-sentences <"$OUT/paragraphs.txt" | "$PYTHON" "$HERE/tag.py" "$OUT"
grep -c '^1	' "$OUT/en-train.conllu" "$OUT/en-dev.conllu"

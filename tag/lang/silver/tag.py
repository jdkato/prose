"""Tags sentences, a JSON array of words per line on stdin, with spaCy's
en_core_web_trf, and writes them as CoNLL-U: every twentieth sentence to
<out>/en-dev.conllu, the rest to <out>/en-train.conllu. A sentence is tagged
once however often it is written."""
import json
import pathlib
import sys

import spacy
import torch
from spacy.tokens import Doc

out = pathlib.Path(sys.argv[1])
if torch.backends.mps.is_available() or torch.cuda.is_available():
    spacy.require_gpu()
# The words are prose's, so only the tagger runs.
nlp = spacy.load("en_core_web_trf", exclude=["parser", "ner", "lemmatizer", "attribute_ruler"])

seen, sentences = set(), []
for line in sys.stdin:
    if line not in seen:
        seen.add(line)
        sentences.append(json.loads(line))

train, dev = open(out / "en-train.conllu", "w"), open(out / "en-dev.conllu", "w")
docs = (Doc(nlp.vocab, words=words) for words in sentences)
for i, doc in enumerate(nlp.pipe(docs, batch_size=64)):
    dest = dev if i % 20 == 0 else train
    for j, token in enumerate(doc, 1):
        dest.write(f"{j}\t{token.text}\t_\t_\t{token.tag_}\t_\t_\t_\t_\t_\n")
    dest.write("\n")

"""Review every spelling in the normative contract, including headings and tables."""
import re
from pathlib import Path

path = Path("docs/contract.md")
text = path.read_text()
review = Path("docs/vocabulary.txt")
pattern = re.compile(r"[\w]+(?:[.-][\w]+)*")
def tokens(source):
    return [(i, m.group()) for i, line in enumerate(source.splitlines(), 1)
            for m in pattern.finditer(line)]

def audit(source):
    ids, terms = set(), set()
    sections = dict(re.findall(r"^### (CAR-\d+)\n(.+)$", source, re.M))
    if set(sections) != {f"CAR-{n:02d}" for n in range(1,13)}:
        raise ValueError("Missing rule")
    for row in source.splitlines():
        if not row.startswith("| G"):
            continue
        key, term, meaning, uses = map(str.strip, row[1:-1].split("|"))
        if not meaning or key in ids or term.casefold() in terms:
            raise ValueError(f"Invalid or duplicate {row}")
        ids.add(key)
        terms.add(term.casefold())
        for use in uses.split(", "):
            if not re.search(r"\b" + re.escape(term) + r"(?:s|es)?\b", sections[use], re.I):
                raise ValueError(f"Missing {term} in {use}")
    if ids != {f"G{n:02d}" for n in range(1,54) if n not in (1,24,25,31,44)}:
        raise ValueError("Missing definition")
    vocabulary = set()
    for line in review.read_text().splitlines():
        kind, *words = line.split()
        if kind not in ("glossary","literal","structure","prose") or vocabulary.intersection(words):
            raise ValueError(f"Invalid or duplicate classification in {kind}")
        vocabulary.update(words)
    other = list(Path("docs").glob("contract*.md"))
    if other != [path]:
        raise ValueError("Review new normative documents")
    for line, word in sorted(tokens(source)):
        if word not in vocabulary:
            raise ValueError(f"{path}:{line}: review spelling and classification of {word}")
    if vocabulary != {word for _, word in tokens(source)}:
        raise ValueError("Stale vocabulary")
    print(f"{len(ids)} terms, {len(vocabulary)} spellings in {len(sections)} rules")

audit(text)
for broken in (text + " UndefinedThing", text.replace("Keyspace", "KeySpace", 1),
               text.replace("| G02 | product |", "| G02 | replica |"),
               text.replace("| G03 |", "| G02 |")):
    try:
        audit(broken)
    except ValueError:
        continue
    raise SystemExit("Invalid glossary survived")

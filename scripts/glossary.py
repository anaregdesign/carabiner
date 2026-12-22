"""Review every spelling in the normative contract, including headings and tables."""
import re
from pathlib import Path

path = Path("docs/contract.md")
text = path.read_text()
review = Path("docs/vocabulary.txt")
pattern = re.compile(r"[\w]+(?:[.-][\w]+)*")
host = {f"CAR-{n:02d}" for n in range(1, 13)}
chart = {f"CAR-HA-{n:02d}" for n in range(1, 5)}


def tokens(source):
    return [(i, m.group()) for i, line in enumerate(source.splitlines(), 1)
            for m in pattern.finditer(line)]


def audit(source):
    ids, terms = set(), set()
    rules = [section.split("\n", 1) for section in source.split("\n### ")[1:]]
    sections = dict(rules)
    if len(sections) != len(rules) or set(sections) != host | chart:
        raise ValueError("Missing or duplicate rule")
    for row in source.splitlines():
        if not row.startswith("| G"):
            continue
        key, term, meaning, uses = map(str.strip, row[1:-1].split("|"))
        if not term or not meaning or key in ids or term.casefold() in terms:
            raise ValueError(f"Invalid or duplicate {row}")
        ids.add(key)
        terms.add(term.casefold())
        spelling = r"\b" + re.escape(term) + r"(?:s|es)?\b"
        # The common words "all" and "serve" are also role identifiers.
        if term in ("serve", "all"):
            spelling = rf"\b{term} roles?\b"
        found = {name for name, rule in rules if re.search(spelling, rule, re.I)}
        # Existing host references identify the defining rules. Chart
        # references additionally cover every occurrence in the four new rules.
        references = set(uses.split(", "))
        if not references <= found or references & chart != found & chart:
            raise ValueError(f"Check references for {term} in {uses}")
    if ids != {f"G{n:02d}" for n in range(1, 77) if n not in (1, 24, 25, 31, 44)}:
        raise ValueError("Missing definition")
    vocabulary = set()
    for line in review.read_text().splitlines():
        kind, *words = line.split()
        if kind not in ("glossary", "literal", "structure", "prose") or (
                vocabulary.intersection(words) or len(set(words)) != len(words)):
            raise ValueError(f"Invalid or duplicate classification in {kind}")
        vocabulary.update(words)
    if list(Path("docs").glob("contract*.md")) != [path]:
        raise ValueError("Review new normative documents")
    words = tokens(source)
    for line, word in words:
        if word not in vocabulary:
            raise ValueError(f"{path}:{line}: review spelling and classification of {word}")
    if vocabulary != {word for _, word in words}:
        raise ValueError("Stale vocabulary")
    return f"{len(ids)} terms, {len(vocabulary)} spellings, {len(words)} occurrences in {len(rules)} rules"


print(audit(text))
for broken in (text + " UndefinedThing", text.replace("Keyspace", "KeySpace", 1),
               text.replace("| G02 | product |", "| G02 | replica |"),
               text.replace("| G03 |", "| G02 |"),
               text.replace("Hitch Store voters", "Hitch store voters"),
               text.replace("### CAR-HA-04", "### CAR-HA-03"),
               text.replace("### CAR-HA-04\n", "### CAR-HA-04\nRequire anti-affinity. ")):
    try:
        audit(broken)
    except ValueError:
        continue
    raise SystemExit("Invalid glossary survived")

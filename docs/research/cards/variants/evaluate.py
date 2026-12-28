"""Offline comparison on the separate variants fixture. Run without -O."""
import csv
import re
import sys
from pathlib import Path

HERE = Path(__file__).parent
MODES = {'words': (False, False), 'fold': (True, False),
         'prefix': (False, True), 'both': (True, True)}


def rows(name):
    with (HERE / name).open(encoding='utf-8', newline='') as f:
        yield from csv.DictReader(f, delimiter='\t')


def tokens(text, fold):
    text = text.casefold()
    if fold:
        text = text.replace('ё', 'е')
    return set(re.findall(r'[^\W_]+', text))


def search(cards, project, query, fold, prefix):
    words = tokens(query, fold)
    if project not in ('A', 'B') or not words:
        raise ValueError('invalid project or empty query')
    hits = set()
    for key, (scope, text) in cards.items():
        if scope not in ('shared', project):
            continue
        terms = tokens(text, fold)
        if prefix:
            match = all(any(t.startswith(w) for t in terms) for w in words)
        else:
            match = words <= terms
        if match:
            hits.add(key)
    return hits


def evaluate(cards, cases):
    reverse = dict(reversed(cards.items()))
    for project in ('A', 'B'):
        local = {k: v for k, v in cards.items() if v[0] != ('B' if project == 'A' else 'A')}
        for case in cases:
            query = case['query']
            want = set() if case[project] == '-' else set(case[project].split(','))
            assert want <= local.keys(), (project, query, want)
            outputs = []
            for mode in MODES.values():
                got = search(cards, project, query, *mode)
                assert got <= local.keys(), (project, query, got)
                for subset in (reverse, local):
                    assert got == search(subset, project, query, *mode), (project, query, mode)
                outputs.append(got)
            base, fold, prefix, both = outputs
            assert base <= fold & prefix and fold | prefix <= both
            yield project, query, want, *outputs


def main():
    cards = {}
    for row in rows('cards.tsv'):
        assert row['id'] not in cards and row['scope'] in ('shared', 'A', 'B')
        cards[row['id']] = row['scope'], row['title'] + '\n' + row['body']
    cases = list(rows('queries.tsv'))
    assert len(cards) == 10 and len(cases) == len({c['query'] for c in cases}) == 27
    results = list(evaluate(cards, cases))
    print('project', 'query', 'expected', *MODES, sep='\t')
    for project, query, *groups in results:
        print(project, query, *(','.join(sorted(g)) or '-' for g in groups), sep='\t')
    for col, mode in enumerate(MODES, 3):
        pairs = [(r[2], r[3], r[col]) for r in results]
        print(mode, 'exact', sum(w == g for w, _, g in pairs),
              'TP', sum(len(w & g) for w, _, g in pairs),
              'FP', sum(len(g - w) for w, _, g in pairs),
              'FN', sum(len(w - g) for w, _, g in pairs),
              'fixed', sum(b != w == g for w, b, g in pairs),
              'broken', sum(b == w != g for w, b, g in pairs))


if __name__ == '__main__':
    if not __debug__:
        sys.exit('Run without -O to check project boundaries and results')
    main()

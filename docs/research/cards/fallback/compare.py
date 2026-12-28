"""Compare returned sets, not search cost. Run from this directory or by path."""
import csv
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / 'variants'))
from evaluate import evaluate


def rows(name):
    with (HERE / name).open(encoding='utf-8', newline='') as f:
        return list(csv.DictReader(f, delimiter='\t'))


def report(label, pairs):
    print(label, 'pairs', len(pairs), 'exact', sum(w == g for w, _, g in pairs),
          'changed', sum(b != g for _, b, g in pairs),
          'fixed', sum(b != w == g for w, b, g in pairs),
          'broken', sum(b == w != g for w, b, g in pairs),
          'TP', sum(len(w & g) for w, _, g in pairs),
          'FP', sum(len(g - w) for w, _, g in pairs),
          'FN', sum(len(w - g) for w, _, g in pairs))


def main():
    data = rows('cards.tsv')
    cards = {r['id']: (r['scope'], r['title'] + '\n' + r['body']) for r in data}
    assert len(cards) == len(data) == 10
    assert all(scope in ('A', 'B', 'shared') for scope, _ in cards.values())
    cases = rows('queries.tsv')
    assert len(cases) == len({c['query'] for c in cases}) == 12
    modes = {'words': [], 'both': [], 'fallback': []}
    print('project', 'query', 'expected', *modes, sep='\t')
    for project, query, want, base, _, _, both in evaluate(cards, cases):
        answers = base, both, base or both
        for pairs, got in zip(modes.values(), answers, strict=True):
            pairs.append((want, base, got))
        print(project, query, *(','.join(sorted(g)) or '-' for g in (want, *answers)), sep='\t')
    for mode, pairs in modes.items():
        report(mode, pairs)
        for filled in (False, True):
            report(mode + ('/filled' if filled else '/empty'),
                   [p for p in pairs if bool(p[1]) == filled])


if __name__ == '__main__':
    if not __debug__:
        sys.exit('Run without -O to enable checks')
    main()

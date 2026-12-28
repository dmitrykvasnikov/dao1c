"""Compare a query and its manually specified refinement on the same cards."""
import csv
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / 'variants'))
from evaluate import MODES, search


def rows(path):
    with (HERE / path).open(encoding='utf-8', newline='') as f:
        return list(csv.DictReader(f, delimiter='\t'))


def run(cards, project, query, extra):
    words = search(cards, project, query, *MODES['words'])
    both = search(cards, project, query, *MODES['both'])
    refined = search(cards, project, query + ' ' + extra, *MODES['both'])
    assert words <= both and refined <= both
    return words, both, refined


def main():
    data = rows('../fallback/cards.tsv')
    cards = {r['id']: (r['scope'], r['title'] + '\n' + r['body']) for r in data}
    assert len(cards) == len(data) == 10
    cases = rows('cases.tsv')
    assert len(cases) == 8
    modes = {'words': [], 'both': [], 'refined': []}
    print('project', 'query', 'add', 'expected', *modes, sep='\t')
    for project in ('A', 'B'):
        local = {k: v for k, v in cards.items() if v[0] in ('shared', project)}
        pairs = {}
        for c in cases:
            query, extra = c['query'], c['add']
            want = set() if c[project] == '-' else set(c[project].split(','))
            pairs.setdefault((query, c['question']), []).append(want)
            outputs = run(cards, project, query, extra)
            for subset in (local, dict(reversed(cards.items()))):
                assert outputs == run(subset, project, query, extra)
            for results, got in zip(modes.values(), outputs, strict=True):
                assert want | got <= local.keys()
                results.append((want, got))
            print(project, query, extra,
                  *(','.join(sorted(g)) or '-' for g in (want, *outputs)), sep='\t')
        assert len(pairs) == 4
        assert all(len(p) == 2 and p[0] != p[1] for p in pairs.values())
    for mode, results in modes.items():
        print(mode, 'exact', sum(w == g for w, g in results),
              'TP', sum(len(w & g) for w, g in results),
              'FP', sum(len(g - w) for w, g in results),
              'FN', sum(len(w - g) for w, g in results))
    changes = [(w, b, r) for (w, b), (_, r) in zip(modes['both'], modes['refined'], strict=True)]
    print('refined vs both', 'fixed', sum(b != w == r for w, b, r in changes),
          'broken', sum(b == w != r for w, b, r in changes),
          'lost TP', sum(len((w & b) - r) for w, b, r in changes),
          'removed FP', sum(len((b - w) - r) for w, b, r in changes))


if __name__ == '__main__':
    if not __debug__:
        sys.exit('Run without -O to enable checks')
    main()

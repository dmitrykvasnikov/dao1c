"""Standalone lexical controls for the small TSV fixture, not a CLI backend."""
import argparse
import csv
import unicodedata
from collections import Counter
from pathlib import Path


REASONS = ['', 'subsequence', 'osa1', 'prefixes', 'initials', 'words',
           'substring', 'exact-ru', 'exact-name']


def rows(name):
    with Path(__file__).with_name(name + '.tsv').open(encoding='utf8', newline='') as f:
        return list(csv.DictReader(f, delimiter='\t'))


def normalize(text):
    return unicodedata.normalize('NFC', text.strip())


def fold(text):
    return text.casefold().replace('ё', 'е')


def parts(text):
    result = []
    word = ''
    for c in text:
        if word and (not c.isalnum() or (word[-1].islower() and c.isupper())):
            result.append(fold(word))
            word = ''
        if c.isalnum():
            word += c
    if word:
        result.append(fold(word))
    return result


def osa(a, b):
    d = [[i] + [0] * len(b) for i in range(len(a) + 1)]
    d[0] = list(range(len(b) + 1))
    for i, x in enumerate(a, 1):
        for j, y in enumerate(b, 1):
            cost = min(d[i-1][j] + 1, d[i][j-1] + 1, d[i-1][j-1] + (x != y))
            if i >= 2 and j >= 2 and x == b[j-2] and y == a[i-2]:
                cost = min(cost, d[i-2][j-2] + 1)
            d[i][j] = cost
    return d[-1][-1]


def score(query, value, field, variant):
    query, value = normalize(query), normalize(value)
    q, v = fold(query), fold(value)
    words = parts(query)
    if not words:
        return 0
    if q == v:
        return 8 if field == 'name' else 7
    a = ''.join(words)
    if len(a) < 3:
        return 0
    if q in v:
        return 6
    if variant == 'A':
        return 0
    tokens = parts(value)
    if Counter(words) <= Counter(tokens):
        return 5
    if a == ''.join(t[0] for t in tokens):
        return 4
    if len(words) == len(tokens) >= 2 and all(t.startswith(w) for w, t in zip(words, tokens)):
        return 3
    b = ''.join(tokens)
    if variant in 'DE' and len(a) >= 5 and abs(len(a)-len(b)) <= 1 and osa(a, b) == 1:
        return 2
    if variant in 'CE' and len(a) >= 5 and len(b) <= 3 * len(a):
        remaining = iter(b)
        if all(c in remaining for c in a):
            return 1
    return 0


def search(objects, query, variant):
    hits = []
    for obj in objects:
        # Equal scores within one object keep the first field.
        points, best = 0, None
        for field in ('name', 'ru'):
            if obj[field] != '-':
                n = score(query, obj[field], field, variant)
                if n > points:
                    points, best = n, field
        if points:
            hits.append((-points, obj['id'], best))
    counts = Counter(n for n, _, _ in hits)
    return [(key, field, REASONS[-n], counts[n] > 1)
            for n, key, field in sorted(hits)]


def report(split):
    objects = rows('objects')
    queries = [r for r in rows('queries') if r['split'] == split]
    for variant in 'ABCDE':
        totals = Counter()
        for row in queries:
            hits = search(objects, row['query'], variant)
            ids = [h[0] for h in hits]
            gold = row['gold'].split(',')
            if row['class'] == 'absent':
                totals['false'] += bool(hits)
                totals['absent'] += 1
            elif row['class'] == 'ambiguous':
                totals['found'] += len(set(gold).intersection(ids[:5]))
                totals['expected'] += len(gold)
            elif row['class'] != 'semantic':
                totals['single'] += 1
                for k in (1, 3, 5):
                    totals[k] += gold[0] in ids[:k]
            detail = ' '.join(f'{key}:{field}:{reason}' + ('=' if tie else '')
                              for key, field, reason, tie in hits)
            print(variant, row['query'], row['gold'], detail or '-', sep='\t')
        print(variant, 'Top1/3/5:', *(f"{totals[k]}/{totals['single']}" for k in (1, 3, 5)),
              f"ambiguous@5: {totals['found']}/{totals['expected']}",
              f"false: {totals['false']}/{totals['absent']}")


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('split', choices=['dev', 'test'])
    report(parser.parse_args().split)

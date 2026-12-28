"""Offline fixture comparison, not a search API. Run with python3 -B."""
import csv
import re
import sqlite3
import sys
from pathlib import Path

HERE = Path(__file__).parent


def rows(name):
    with (HERE / name).open(encoding='utf-8', newline='') as f:
        yield from csv.DictReader(f, delimiter='\t')


def tokens(text):
    return re.findall(r'[^\W_]+', text.casefold())


def search(db, project, query):
    words = set(tokens(query))
    if project not in ('A', 'B') or not words:
        raise ValueError('invalid project or empty query')
    # Scope and card identifiers are metadata, never searchable text.
    visible = {i: text for i, (scope, text) in cards.items()
               if scope in ('shared', project)}
    literal = {i for i, text in visible.items() if query.casefold() in text.casefold()}
    all_words = {i for i, text in visible.items() if words <= set(tokens(text))}
    match = ' AND '.join(f'"{w}"' for w in sorted(words))
    indexed = set()
    sql = """SELECT rowid, snippet(idx, 0, '[', ']', '…', 64)
             FROM idx WHERE idx MATCH ? AND scope IN ('shared', ?)"""
    for i, fragment in db.execute(sql, (match, project)):
        assert i in visible and i not in indexed, (project, query, i)
        assert fragment.replace('[', '').replace(']', '') == visible[i]
        assert set(tokens(' '.join(re.findall(r'\[(.*?)\]', fragment)))) == words
        indexed.add(i)
    return literal, all_words, indexed


def compare(order):
    db = sqlite3.connect(':memory:')
    try:
        db.execute("CREATE VIRTUAL TABLE idx USING fts5(text, scope UNINDEXED, tokenize='unicode61')")
        db.executemany('INSERT INTO idx(rowid,scope,text) VALUES (?,?,?)',
                       ((i, *cards[i]) for i in order))
        for args in [('C', 'склада'), ('A', '  '), ('B', '"*')]:
            try:
                search(db, *args)
            except ValueError:
                continue
            raise AssertionError(args)
        results = []
        for case in rows('queries.tsv'):
            for project in ('A', 'B'):
                expected = case[project]
                want = set() if expected == '-' else {links[k] for k in expected.split(',')}
                assert all(cards[i][0] in ('shared', project) for i in want)
                results.append((project, case['query'], want, *search(db, project, case['query'])))
        return results
    finally:
        db.close()


if __name__ == '__main__':
    if not __debug__:
        sys.exit('Run without -O: assertions check source links and snippets')
    cards, links = {}, {}
    for line, row in enumerate(rows('cards.tsv'), 2):
        assert row['id'] not in links
        links[row['id']] = line
        cards[line] = row['scope'], row['title'] + '\n' + row['body']
    results = compare(cards)
    assert results == compare(reversed(cards))
    print('project', 'query', 'expected', 'literal', 'words', 'fts5', sep='\t')
    for project, query, *groups in results:
        print(project, query, *(','.join(k for k, i in links.items() if i in g) or '-'
                                for g in groups), sep='\t')
    for col, method in enumerate(['literal', 'words', 'fts5'], 3):
        pairs = [(r[2], r[col]) for r in results]
        print(method, 'exact', sum(w == g for w, g in pairs),
              'TP', sum(len(w & g) for w, g in pairs),
              'FP', sum(len(g - w) for w, g in pairs),
              'FN', sum(len(w - g) for w, g in pairs))

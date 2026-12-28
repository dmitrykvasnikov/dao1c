import io
import unittest
from contextlib import redirect_stdout
from pathlib import Path

from compare import osa, parts, report, rows, score, search


class Comparison(unittest.TestCase):
    def test_boundaries(self):
        self.assertEqual(parts('УчётЦен_1-РТУ'), ['учет', 'цен', '1', 'рту'])
        self.assertEqual(score(' УЧЕ\u0308Т ', 'Учет', 'name', 'A'), 8)
        self.assertEqual(score('Це', 'Цены', 'name', 'E'), 0)
        self.assertEqual(score('РФ', 'РФ', 'name', 'E'), 8)
        self.assertEqual(score('---', '---', 'ru', 'E'), 0)
        self.assertEqual(score('цен цен', 'УчетЦен', 'name', 'B'), 0)

    def test_edits(self):
        self.assertEqual(osa('Склад', 'Скалд'), 1)
        self.assertEqual(osa('CA', 'ABC'), 3)  # unrestricted Damerau would give 2
        for v, expected in zip('ABCDE', [0, 0, 1, 2, 2]):
            self.assertEqual(score('Склды', 'Склады', 'name', v), expected)

    def test_priority(self):
        data = [dict(id='A', name='УчетЦен', ru='Цена'),
                dict(id='B', name='Цена', ru='Цена')]
        self.assertEqual(search(data, 'Цена', 'E'),
                         [('B', 'name', 'exact-name', False), ('A', 'ru', 'exact-ru', False)])

    def test_order(self):
        data = rows('objects')
        ids = {o['id'] for o in data}
        self.assertEqual(len(ids), len(data))
        for r in rows('queries'):
            self.assertTrue(set(r['gold'].split(',')) <= ids | {'-'})
            for v in 'ABCDE':
                hits = search(data, r['query'], v)
                self.assertEqual(hits, search(data[::-1], r['query'], v))
                self.assertEqual(len(hits), len({hit[0] for hit in hits}))

    def test_replay(self):
        output = io.StringIO()
        with redirect_stdout(output):
            report('dev')
            report('test')
        expected = Path(__file__).with_name('expected.txt').read_text(encoding='utf8')
        self.assertEqual(output.getvalue(), expected)


if __name__ == '__main__':
    unittest.main()

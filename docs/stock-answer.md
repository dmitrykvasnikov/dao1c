# Сколько ноутбуков на основном складе после Р1?

**После исходного проведения — 7, после отмены — 10, после изменения расхода с 3 до 2 и перепроведения — 8.** Это разные состояния учебной 0.4 на один момент остатков — 04.01.2026 00:00. Не три последовательных дня и не сведения о текущем складе.

**Уточнить:** «В какой базе и на какой момент смотрим остаток? Р1 проведён на 3 ноутбука, отменён или уже перепроведён на 2?»

## Ответ зависит от источника

- **Есть только код.** Число неизвестно. В `Documents/РасходТоваров/Ext/ObjectModule.bsl:4–11` обработчик `ОбработкаПроведения` выбирает набор `ТоварыНаСкладах` для записи и добавляет расход на каждую строку. Склад берётся из шапки, количество — из строки без смены знака. В `Documents/ПоступлениеТоваров/Ext/ObjectModule.bsl:7` направление обратное. Ни начальный остаток, ни фактические строки Р1, ни успешность записи из этого не следуют. [Описание снимка 0.4](posting.md#что-следует-из-снимка).
- **Даны учебные строки.** При пустом начале, проведённых документах и отсутствии других движений ожидаем 10 − 3 = **7**. П2 добавляет 5 на **резервный** склад. 12 — сумма по двум складам, не ответ на вопрос. [Условия и строки](educational-trade.md#данные-и-контрольный-расчёт).
- **Есть протоколы чтений.** На отдельной копии [E04](posting.md#что-прочитал-новый-сеанс) новый сеанс подтвердил 7. В исходной учебной базе [E05](posting.md#e05) повтор без правок оставил 7, отмена вернула 10. Там же [E06](posting.md#e06) после правки подтвердил 8. Это наблюдения 27.12.2026 на 1С 8.5.1.1529, а не новый запрос к базе.

## Сверка на 04.01.2026 00:00

П1, П2 и Р1 датированы 1, 2 и 3 января в полдень. В E04 срезы на полночь 1–4 января ретроспективные. В E05 и E06 сравниваем отдельные чтения на одну дату остатков. В E05 документы созданы заново, не перенесены из E04.

| Чтение | Ноутбуки на основном: расчёт → чтение | Мониторы на основном | Ноутбуки на резервном | Записей всего |
|---|---|---:|---:|---:|
| E04, исходное проведение | 10 − 3 → 7 | 16 | 5 | 5 |
| E05, исходное проведение | 10 − 3 → 7 | 16 | 5 | 5 |
| E05, повтор без правок | 10 − 3 → 7 | 16 | 5 | 5 |
| E05, отмена | 10 − 0 → 10 | 20 | 5 | 3 |
| E06, до проведения | 10 − 0 → 10 | 20 | 5 | 3 |
| E06, снова проведён | 10 − 3 → 7 | 16 | 5 | 5 |
| E06, перепроведён на 2 | 10 − 2 → 8 | 16 | 5 | 5 |

После отмены обе строки документа остались, но записей Р1 нет. После правки старый расход 3 не суммируется с новым 2: иначе получилось бы 5, а не 8. Замена подтверждена проверкой состава записей в E06, не самим вызовом `Добавить()` и не одним совпадением итогов.

## Повтор без 1С

27.12.2026 · Linux · Bash, Go, Python 3.9+ без `-O`. Из корня проекта. В `examples/trade-05` нет `ConfigDumpInfo.xml`, напрямую `dump methods` и `dump source` каталог не принимают. Поэтому для демонстрации берём [синтетику двух направлений](warehouse-choice.md): начало расхода 0.5 без контроля остатка и его копию с приходом. Это **не** повторное чтение выгрузки 0.4. Сверяем строки 3–13 с описанием E04, не исполняем BSL.

```bash
(
  set -eu
  t=$(mktemp -d)
  trap 'rm -rf "$t"' EXIT
  go build -o "$t/dao1c" ./cmd/dao1c
  cp -R examples/trade-02 "$t/plain"
  cp examples/e09/Documents/РасходТоваров.xml "$t/plain/Documents/"
  sed -i '/<Document>/a\      <Document>РасходТоваров</Document>' "$t/plain/Configuration.xml"
  src=examples/trade-05/Documents/РасходТоваров/Ext/ObjectModule.bsl
  for n in РасходТоваров ПоступлениеТоваров; do
    dir="$t/plain/Documents/$n/Ext"
    mkdir -p "$dir"
    { head -n 12 "$src"; tail -n 3 "$src"; } > "$dir/ObjectModule.bsl"
  done
  sed -i '7s/\.Расход;/.Приход;/' "$t/plain/Documents/ПоступлениеТоваров/Ext/ObjectModule.bsl"
  cd "$t"
  ./dao1c dump methods plain ОбработкаПроведения
  for d in ПоступлениеТоваров РасходТоваров; do
    ./dao1c dump source plain "Documents/$d/Ext/ObjectModule.bsl" 3 13
  done
)
```

Расчёт не зависит от CLI. Читаем строки документов из задания, а не из столбцов с итогами. Для каждого состояния заново формируем ожидаемые движения; состояние Р1 и правку до 2 задаём по сценарию. Сравниваем с таблицами отчёта, не с первичными данными ИБ. Разбор рассчитан на текущую разметку этих двух файлов.

```bash
python3 - <<'PY'
from pathlib import Path
from collections import Counter

def table(file, header, size):
    lines = Path('docs/'+file+'.md').read_text().splitlines()
    start, = [i for i,s in enumerate(lines) if s.startswith('| '+header+' |')]
    rows = lines[start+2:start+2+size]
    assert len(rows) == size and all(s.startswith('| ') for s in rows)
    assert not lines[start+2+size].startswith('|')
    return [[v.strip() for v in s.strip('|').split('|')] for s in rows]

docs = {}
for title, moment, store, items, _ in table('educational-trade','Документ',3):
    name, kind = title.split(', ')
    sign = {'поступление':1, 'расход':-1}[kind]
    docs[name] = [(store,item,sign*int(n)) for pair in items.split(', ')
                  for item,n in [pair.split()]]
assert set(docs) == {'П1','П2','Р1'}

def check(step, row, receipts, expense, count=None):
    moves = [m for name in ['П1','П2'][:receipts] for m in docs[name]]
    if expense:
        for store,item,n in docs['Р1']:
            if expense == 'правка' and item == 'Ноутбук':
                n = -2
            moves.append((store,item,n))
    balance = Counter()
    for store,item,n in moves:
        balance[store,item] += n
    keys = [('Основной','Ноутбук'),('Основной','Монитор'),('Резервный','Ноутбук')]
    assert set(balance) <= set(keys)
    actual = [int(x) for x in row[-2].split(' / ')] + [int(row[-1])]
    assert [balance[k] for k in keys] == actual, (step,balance,actual)
    if count is not None:
        assert len(moves) == int(count)
    print(step, row[0], actual, len(moves))

for i,row in enumerate(table('posting','Регистратор',4)):
    assert row[0] == ['—','П1','П2','Р1'][i] and row[3] == f'0{i+1}.01 00:00'
    check('E04',row,min(i,2),i == 3)
for row,on in zip(table('posting','После операции',3),[True,True,False]):
    assert row[1:3] == (['Да','2 / 2'] if on else ['Нет','0 / 0'])
    check('E05',row,2,on,row[3])
for row,state in zip(table('posting','Состояние Р1',3),[False,True,'правка']):
    assert row[1] == {False:'нет',True:'3 / 4','правка':'2 / 4'}[state]
    check('E06',row,2,state,row[2])
PY
```

**Памятка:** назвать базу, версию, момент, склад, товар и состояние регистратора. Отдельно указать, что следует из кода, что рассчитано при заданных условиях и что прочитано в конкретном опыте. Для текущего остатка без свежих данных не подставлять последнее известное число.

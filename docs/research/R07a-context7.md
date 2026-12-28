# R07a · Что Context7 находит по 1С

27.12.2026 · агент dao1c. Дополнение к [R07](R07-sources.md) и [R08](R08-help.md). **Использовать для поиска ссылок**, не как справочник сборки 8.5.1.1529. Новые для обзора источники с непосредственной пользой — правила EDT и документация YAxUnit. Установка и интеграция не нужны для чтения.

## Как проверено

**Э** — реальная выдача HTTP API v2 без ключа, не запуск MCP или 1С. В сессии есть инструкция Context7, но инструменты MCP Context7 не обнаружены. GET `https://context7.com/api/v2/libs/search` с `libraryName` и `query=BSL platform` (для YAxUnit — `query=1C`), затем GET `https://context7.com/api/v2/context` с `libraryId`, `query` и `type=txt`. Пример второго шага:

```sh
curl -sSG https://context7.com/api/v2/context --data-urlencode libraryId=/1c-company/v8-code-style --data-urlencode 'query=BeginTransaction transaction' --data-urlencode type=txt
```

**Д** — прочитан первоисточник. Ревизии ниже проверены отдельно, не обязательно совпадают со снимком индекса. Числа — фрагменты на момент поиска, не число методов и не оценка покрытия.

| Поиск → ID | Э: что получилось | Д: что использовать и где остановиться |
|---|---|---|
| `1C:Enterprise` → `/websites/1c-dn_library` (11 919) | `Writing register records implicitly when posting documents RecordSet.Write` первым вернул нужный стандарт из R07. `Неявная запись движений при проведении документа` первым дал урок изменения проведения. | [Оригинал 1C:DN](https://1c-dn.com/library/writing_register_records/) сверили: рекомендация не писать явно и исключение, не запрет. В поиске `versions` пуст, сборка не установлена. |
| `1С` → `/1c-company/v8-code-style` (1 281) | `Проверка транзакций НачатьТранзакцию ОтменитьТранзакцию` — HTTP 404; другой русский запрос об откате — `no_relevant_snippets`. Запрос из примера выше нашёл правило фиксации. | [Начало](https://github.com/1C-Company/v8-code-style/blob/465bf574a7e6fd28639fe24238583781974e1b48/bundles/com.e1c.v8codestyle.bsl/markdown/ru/begin-transaction.md) и [отмена](https://github.com/1C-Company/v8-code-style/blob/465bf574a7e6fd28639fe24238583781974e1b48/bundles/com.e1c.v8codestyle.bsl/markdown/ru/rollback-transaction.md): при ревью 4.6 проверить отсутствие опасных операций между началом и `Попытка`, между `Исключение` и отменой. Например, не писать диагностический файл до отката. Правила анализа, не доказательство отката. |
| `YAxUnit` → `/bia-technologies/yaxunit` (1 218) | `транзакции откат данных после теста` дал ссылку на нужную главу. В каталоге есть версии 25.04 и 25.12, запрос без выбора версии. | [Удаление тестовых данных](https://github.com/bia-technologies/yaxunit/blob/8b225d1bd5ff8682a7a393cf967946316b566f38/documentation/docs/features/test-data/test-data-deletion.md): `ВТранзакции()` на тест, набор или модуль. Кандидат R11. Автооткат теста не заменяет проверку собственной транзакции и чтение в новом сеансе; ранее сохранённые пары так не убрать. |
| `1С` → `/1c-syntax/ssl_3_1` (197) | `ОбщегоНазначения.ЗначениеРеквизитаОбъекта` первым дал **множественное** `ЗначенияРеквизитовОбъекта`, источник — корень репозитория. По `БСП` среди пяти результатов нужной библиотеки не было. | [README](https://github.com/1c-syntax/ssl_3_1/tree/035b75185e5d263a0b714388152d13823544cd86): БСП ред. 3.1, не глобальный контекст платформы. Проверять точное объявление в модуле целевого релиза. |
| `1C:Enterprise` → `/monsterkot/1c-platform-knowledge` (1 521) | `EventSubscription Source DocumentObject BeforeWrite` дал события HTML-документов вместо подписки. | [README](https://github.com/monsterkot/1c-platform-knowledge/tree/4a66d6e59645c2be93d0b754e9596e48ab13e2a2): YAML и поиск по материалам 1C:DN. Не независимое подтверждение. |

Только каталог (**Э**, содержание здесь не проверяли): `BSL` → `/1c-syntax/bsl-parser`, `/1c-syntax/bsl-language-server`, `/dach-coin/rlm-tools-bsl`; `Vanessa Automation` → `/pr-mex/vanessa-automation`. Не путать `1C:Enterprise` с 1С:Элемент или Битрикс в соседних результатах.

## Ограничения

Внешний сервис: только публичные общие запросы, без кода проекта, данных и параметров стенда. [Условия Context7](https://context7.com/terms); доступ без ключа в опыте не гарантирует дальнейшего доступа и не даёт прав на распространение оригиналов. По метаданным лицензий GitHub: v8-code-style — EPL-2.0, YAxUnit — Apache-2.0, ssl_3_1 — CC BY 4.0, у monsterkot лицензия не определена. Область действия для каждого файла не проверяли; по 1C:DN см. R07. Корпус не собирали. Для вывода о конкретной базе нужны её снимок, версия, при необходимости согласованный опыт.

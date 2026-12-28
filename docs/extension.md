# Что добавляет расширение к проведению расхода?

27.12.2026 · Linux · [основа](../examples/e09/) и [отдельное расширение](../examples/e09-cfe/) — собственные синтетические деревья, не для загрузки в 1С.

В [основе](../examples/e09/Documents/РасходТоваров/Ext/ObjectModule.bsl#L3) `ОбработкаПроведения` выбирает набор для записи и [делегирует заполнение расхода](delegation.md). В [расширении](../examples/e09-cfe/Documents/РасходТоваров/Ext/ObjectModule.bsl#L3) над другой процедурой стоит `&После("ОбработкаПроведения")`. В ней при пустой таблице `Товары` устанавливается `Отказ = Истина` (5–6). Поэтому к ответу по основе добавляется **возможный отказ для пустого документа**, а не замена всей процедуры проведения. Это не [подписка перед записью](delegation.md#подписка-без-прямого-вызова). Подключение расширения, применимость, порядок исполнения и результат записи не установлены.

## Как проверить

```sh
go build -o bin/dao1c ./cmd/dao1c
b=examples/e09
e=examples/e09-cfe
p=Documents/РасходТоваров/Ext/ObjectModule.bsl
bin/dao1c dump document-adoption "$b" "$e" РасходТоваров
bin/dao1c dump methods "$b" ОбработкаПроведения
bin/dao1c dump source "$b" "$p" 3 6
bin/dao1c dump find "$e" '&После("ОбработкаПроведения")'
bin/dao1c dump methods "$e" Контроль_ОбработкаПроведения
bin/dao1c dump source "$e" "$p" 3 8
go test -count=1 -run '^TestDocumentAdoptionCLI$' ./cmd/dao1c
```

1. [document-adoption](../internal/dump/adoption.go) проверяет по одной декларации документа в каждом `Configuration.xml`, путь и точное имя в XML. У [документа основы](../examples/e09/Documents/РасходТоваров.xml#L2) UUID начинается с `bbbbbbbb`, у [заимствованного](../examples/e09-cfe/Documents/РасходТоваров.xml#L2) — с `cccccccc`. С основой сравнивается **не собственный UUID расширенного документа**, а полный `ExtendedConfigurationObject` из его свойств, без учёта регистра. Обязателен `ObjectBelonging=Adopted`. Для основы в этом узком сценарии оба свойства должны отсутствовать. Не проверяются `ConfigVersions`, уникальность UUID во всём дереве и назначение конфигурации. Это сверка пары, не автоматический поиск всех расширений.
2. В результате указаны два корня и наличие стандартного `ObjectModule.bsl` в каждом. Нельзя склеивать файлы по одинаковому относительному пути. `methods` в расширении даёт **4–8**, а аннотация находится на **3**. Поэтому читаем с предыдущей строки, сверяем цель, соседство с объявлением, параметры и тело.
3. `find` — текстовый поиск, включая комментарии. Другие пробелы, язык, форма аннотации и другие способы вмешательства могут остаться незамеченными. Для этого короткого примера проверьте весь модуль (`source` 1–10). На произвольном снимке ноль совпадений по строке не доказывает отсутствия перехватов.

## Что означает отсутствие результата

[Тест CLI](../cmd/dao1c/adoption_test.go) меняет только временную копию расширения.

| Условие | Допустимый вывод |
|---|---|
| Расширение не передали или каталог недоступен | Проверена только основа. Недоступный путь — ошибка, не ноль перехватов. |
| Изменили UUID цели, BSL остался прежним | Текст аннотации найден, но связать его с этим документом по UUID нельзя. |
| Убрали строку аннотации, оставив пустую строку | Заимствование подтверждено, процедура есть на 4–8, прежнего `&После` в этом модуле больше нет. |
| Удалили файл модуля | XML всё ещё связан. По ожидаемому пути нет BSL, полнота материалов неизвестна. |

## Основание и границы

[R04](research/R04-dump.md) и [R06](research/R06-metadata.md). Context7 недоступен. Повторно сверены [основной документ](https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cf/Documents/Документ1.xml), [конфигурация расширения](https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Configuration.xml), [заимствование](https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Documents/Документ1.xml#L3-L8) и [аннотация](https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Documents/Документ1/Ext/ObjectModule.bsl#L3-L7) BSL Language Server `1266f1ec`, XML 2.11, [LGPL 3](https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/COPYING.md). Только статическая сверка, чужие файлы не переносились. Там пример для `ПередЗаписью`, не проверка допустимости перехвата проведения на конкретной платформе.

В исходном тестовом наборе нет `ConfigDumpInfo.xml`, у расширения нет `DefaultLanguage`. **Напрямую такой фрагмент наш CLI не примет.** В своей синтетике добавили служебные файлы и язык по образцу `examples/e09`, чтобы использовать обычную проверку Hierarchical без её ослабления. Не дополняйте недостающие данные реальной выгрузки вымышленными. Схема товаров и регистра не моделируется. Для BSL сверены рекомендации [v8-code-style](https://github.com/1C-Company/v8-code-style/tree/465bf574a7e6fd28639fe24238583781974e1b48/bundles/com.e1c.v8codestyle.bsl/markdown/ru) `module-structure-event-regions` и `event-handler-boolean-param` (не сбрасывать отказ); анализатор и 1С не запускались.

# R06 · Что читатель метаданных отдаёт вызывающему коду

24.12.2026 · Статический аудит агента dao1c. **К** — исходники и проверки, записанные в тестах; **?** — не установлено. Наблюдений **Э** нет. Входы D, M и A — разные деревья из [R04](R04-dump.md). Ниже прогноз по коду, а не выдача на этих файлах.

**Вывод.** Для проверки владельца, UUID вложенного реквизита и типа стоит испытать mdclasses. Для вопроса «какие подписки подходят документу?» у bsl-indexer есть отдельный отбор по группе типов. Это существенное различие: в D точный поиск Документ1 в Source пропустит подписку, а по модели mdclasses нельзя надёжно восстановить, каким тегом задан тип. Сначала сравнить ответы с XML вручную, не соединять два индекса.

## Что именно сравнивалось (К)

- **MDC** — 1c-syntax/mdclasses v0.22.0, 37138b4a, как в R03. [Java 21][1], [зависимости][2], [LGPL v3][3]. Локальная библиотека: [MDClasses.createConfiguration][4] для корня, [createSolution][5] для нескольких частей. Проверять конкретный вид MDClass перед обращением к CF. Это не LSP и не выдача MCP.
- **B** — Regsorm/code-index-mcp, ревизия [R02a](R02-pair.md) cc493422, [workspace 1.27.0][6], [MIT][7]. Выбран за независимый разбор Designer XML и связь с картой проведения. У [bsl-extension][8] publish=false: [публичные модули XML][9] доступны из Rust ([lib][10]), но это не обещание стабильного отдельного пакета. Внутренние функции индекса и запросы SQLite ниже — другой слой; получить те же поля через bsl-indexer по одному факту наличия структуры нельзя.
- Оба пути чтения файлов локальны, без необходимости в сервере 1С и платной модели. Требования сборки, переносимость бинарников, скорость, полнота диагностики и совместимость следующей версии **?**. Для поставки B сохранить уведомление MIT; для MDC отдельно проверить условия LGPL для модификаций, замены библиотеки и поставки исходников, для обоих — зависимости и права на данные. Лицензия проекта не выбрана.
- Метод: в прежних внешних копиях сверены объявления, места заполнения, ключи выборок и отдельные тесты. У частичного архива MDC SHA прочитан из заголовка tar, B — копия R02, без повторного подтверждения SHA. Ссылки на строки закреплены на полных ревизиях. Дата доступа выше. Ничего не собирали и не запускали из этих проектов; чужие выгрузки не переносили.

## От документа к данным (К)

| Проверка | MDC | B |
|---|---|---|
| Кто это? | [Document][11]: uuid, name, MdoReference, ObjectBelonging, многоязычный synonym. Пустая строка UUID и пустой синоним допустимы в модели. | Раздельные вызовы [заголовка с языками][12] и [UUID объекта][13]. У поля в StructField один необязательный синоним, не карта переводов. |
| Два Реквизит1 в D | Обходить attributes и tabularSections → [attributes секции][14] отдельно. У [реквизита][15] свои UUID, owner и [getValueType][16]. [DocumentTest][17] проверяет состав коллекций, не разрешение этих тёзок. | [ObjectStructure и StructTabular][18] сохраняют вложенность, но не UUID полей. [type_str][19] — [представление][20], не исходное описание с квалификаторами. См. [тест секции][21]. |
| Где модуль? | [Роль определяет путь][22], в том числе Ext/Form. [Для модулей объекта][23] есть проверка существования, URI, роль и владелец. [Общий модуль][24] получает URI без такой явной проверки. | Внутри индекса [имя файла и каталог формы][25] различают роли; [строка модуля][26] содержит тип, относительный code_path, object_id, расширение и версию при наличии. Ни один такой адрес не указывает строку процедуры. |
| Регистр → регистраторы | [registerRecords][27] — список MdoReference документа. Для обратного ответа можно перебрать документы и проверить каждую ссылку в том же CF. Готовую обратную выдачу в этом пути не подтвердили. | [DataLinkEdge][28] и [тест RegisterRecords][29]: декларация recorder. [get_register_writers][30] выбирает в обе стороны DISTINCT по имени с лимитом; в этой выборке нет разделения по расширению или UUID. |

Контроль для D по [R04](R04-dump.md#где-обрывается-доказательство): шапка — xs:string, поле строки — cfg:CatalogRef.Справочник1. Второе означает объявленный тип ссылки, а не найденный справочник или значение в базе. Чтобы подтвердить цель, найти объект нужного вида в том же снимке и сверить UUID с его XML. Поиск по одному синониму или имени реквизита этого не делает.

**Граница разрешения.** В MDC [CF][31] возвращает Optional конкретного объекта по MdoReference, владельца или модуля по URI и общего модуля по имени. Это уже поиск, а не просто декодирование XML. При этом [карта ссылок][32] строится без функции слияния (повтор ключа грозит исключением), а [карта общих модулей][33] регистронезависима и повторный put заменяет значение. Ни одна не перечисляет конкурирующие варианты. Тёзки из разных секций сами по себе не доказывают коллизию полного ключа.

## Подписка D: почему точного имени мало (К)

1. [EventSubscription][34] хранит event, source как ValueTypeDescription и handler. [Конвертер][35] читает Type и TypeSet в один список; [ValueTypeConverter][36] может убрать префикс. Из типа можно судить о категории, но исходный тег отдельно не сохранён. [Handler][37] сохраняет путь и берёт компоненты с индексами 1 и 2. Для CommonModule.КлиентскийОбщийМодуль.ПередЗаписьюДокумента это имя модуля и метода. Для двухчастной строки второй компонент стал бы модулем, имя метода пустым. [Тест подписки][38] проверяет класс объекта, не эти детали.
2. В B [разделение по последней точке][39] оставляет CommonModule. в handler_module для D. [Тест парсера][40] различает sources, type_sets и предупреждения. [Запись в индекс][41] и [чтение инструментом][42] включают type_sets_json. Не переносить это автоматически на [другой запрос привязок][43], читающий только sources_json из двух списков.
3. Для Document.Документ1 против cfg:DocumentObject в B проверять [семейство и роль][44], а не подстроку. Без квалификации возможен отказ с предупреждением. [exact_only][45] исключает наборы; при нескольких путях выбирается одно лучшее объяснение (exact раньше type_set), не все причины совпадения. См. [интеграционный тест][46].
4. Это кандидат на BeforeWrite. Отдельно нужны XML общего модуля, доступность (в D Server=false), файл и экспортная процедура на строке 1. Нельзя подменить её OnWriteAtServer формы или считать доказанным исполнение при проведении.

## Расширение и неполный снимок (К)

- **A/cf и A/cfe.** В MDC различать исходные документы и [результат слияния][47]. При [сопоставлении списков][48] ключ — getMdoRef, при повторе в дополнительном списке остаётся последнее значение. [Происхождение][49] ведётся по ссылке с владельцем и изменившими расширениями. В B отдельно доступны [ObjectBelonging][50] и UUID; [тест Adopted][51]. В этих путях не подтверждена проверка ExtendedConfigurationObject против UUID базы. Для A сверять вручную b7dafd0a… → 22774ae0… по R04, затем разбирать &После в BSL. Слияние по имени не доказывает заимствование, активацию или порядок.
- **Нет ConfigDumpInfo.** В MDC на изученном пути нет обращения к нему: [корень и дочерний путь][52] строятся из Configuration и полного имени. В B [корни сканирования][53] задаёт Configuration.xml, [перечень объектов][54] читается оттуда же. Опись нужна отдельно для [карты идентификаторов][55] и [версии модуля][56]; пустой результат поиска версии не запрещает строку модуля. Отсутствие Документ1 в описи D не равнозначно отсутствию документа.
- **Нет Documents/Документ1.xml, BSL остался.** В MDC [чтение][57] через [ExtendXStream][58] даёт null и для отсутствующего файла, и для ряда ошибок разбора; [сборка детей][59] отбрасывает null. В B имя может остаться в перечне Configuration, но для обычного ObjectModule [поиск владельца][60] требует файл XML и [построение строки][61] требует UUID. При отсутствии альтернативного XML строка не строится. Это прогноз для чистого индекса, не гарантия удаления старой записи. Не распространять на форму со своим XML.
- **Следствие для [R03](R03-bsl.md).** Текст BSL может по-прежнему разбираться, хотя checkCall потерял сведения о типах модулей. Для проверки именно этой ветки нужна отдельная копия без XML вызываемого общего модуля. Для [R02a](R02-pair.md) четыре RegisterRecords из D дают направления поиска, но не ветвь, знак движения и факт записи. Пропуск XML не превращает отсутствие ребра в доказательство отсутствия расхода.

## Минимальный опыт для согласования (не проводился)

На собственном снимке R03/R04 добавить два одноимённых реквизита разных типов, одну подписку по категории и один регистр с известным документом. Зафиксировать вручную UUID, пути, роли, типы, XML-источники и строки методов. Если доступно своё расширение — отдельно заимствование и перехват. Не создавать базу ради этого сравнения без согласования.

После разрешения на запуск сравнить исходный снимок и три независимые копии: без описи, без XML документа, без XML общего модуля. Каждый раз новый индекс; изменённые копии не загружать в 1С. Раздельно записать результат библиотеки, инструмента и BSL LS, ошибки и пропуски. Критерий: тёзки не слиты, типы и роли верны, у подписки виден способ совпадения, регистратор не выдан за запись, при потере XML не заявлена проверенная цель. Если пробел закрывается одной сверкой по XML, не добавлять ради него второй движок. Решение о стеке отложено.

[1]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/build.gradle.kts#L93-L96
[2]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/build.gradle.kts#L58-L69
[3]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/LICENCE#L1-L4
[4]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdclasses/MDClasses.java#L82-L98
[5]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdclasses/MDClasses.java#L126-L165
[6]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/Cargo.toml#L13-L24
[7]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/LICENSE#L1-L21
[8]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/Cargo.toml#L1-L20
[9]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/mod.rs#L162-L172
[10]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/lib.rs#L25-L33
[11]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/Document.java#L59-L104
[12]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L994-L1015
[13]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_uuid.rs#L43-L76
[14]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/children/ObjectTabularSection.java#L55-L72
[15]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/children/ObjectAttribute.java#L59-L83
[16]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/children/ObjectAttribute.java#L133-L138
[17]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/java/com/github/_1c_syntax/bsl/mdo/DocumentTest.java#L47-L70
[18]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L531-L564
[19]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L1808-L1817
[20]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L1883-L1912
[21]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L2305-L2335
[22]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/designer/DesignerReader.java#L227-L239
[23]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/common/context/AbstractReaderContext.java#L229-L249
[24]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/common/converter/CommonModuleConverter.java#L40-L48
[25]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/modules.rs#L695-L706
[26]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/modules.rs#L290-L307
[27]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/Document.java#L159-L165
[28]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L65-L82
[29]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L2346-L2376
[30]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/tools/get_register_writers.rs#L178-L198
[31]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdclasses/CF.java#L330-L353
[32]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/utils/LazyLoader.java#L269-L272
[33]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/utils/LazyLoader.java#L332-L336
[34]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/EventSubscription.java#L49-L89
[35]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/common/converter/ValueTypeDescriptionConverter.java#L42-L61
[36]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/common/converter/ValueTypeConverter.java#L58-L86
[37]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdo/support/Handler.java#L40-L64
[38]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/java/com/github/_1c_syntax/bsl/mdo/EventSubscriptionTest.java#L35-L46
[39]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/event_subscriptions.rs#L300-L328
[40]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/event_subscriptions.rs#L352-L369
[41]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/subscriptions.rs#L24-L39
[42]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/tools/get_event_subscriptions.rs#L309-L318
[43]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/declarative_bindings.rs#L187-L204
[44]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/tools/subscription_sources.rs#L275-L309
[45]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/tools/subscription_sources.rs#L182-L215
[46]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/tests/event_subscriptions.rs#L151-L177
[47]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/mdclasses/MDClasses.java#L303-L325
[48]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/MDMerger.java#L297-L313
[49]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/MDMerger.java#L753-L773
[50]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L1156-L1175
[51]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/xml/object_attributes.rs#L2032-L2050
[52]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/designer/DesignerReader.java#L140-L174
[53]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/scan.rs#L110-L142
[54]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/full_scan.rs#L189-L205
[55]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/full_scan.rs#L143-L157
[56]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/modules.rs#L266-L289
[57]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/MDReader.java#L101-L103
[58]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/common/xstream/ExtendXStream.java#L143-L159
[59]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/main/java/com/github/_1c_syntax/bsl/reader/common/context/MDCReaderContext.java#L140-L153
[60]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/modules.rs#L790-L804
[61]: https://github.com/Regsorm/code-index-mcp/blob/cc49342245cd0a40699e0bc992904034cc30b32f/crates/bsl-extension/src/index_extras/modules.rs#L244-L269

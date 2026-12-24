# R03 · Можно ли разбирать BSL без своего парсера?

24.12.2026 · Статический аудит dao1c. **К** — прочитаны исходники и отдельные тесты, не запускались. **?** — результат на реальном проекте неизвестен. Поиск по [репозиториям 1c-syntax](https://github.com/orgs/1c-syntax/repositories), затем по зависимостям сервера. Для сервера взята ревизия [R02](R02-sources.md), для двух библиотек — теги требуемых версий. SHA получены из архивов GitHub, не из собранных JAR. Не устанавливали зависимости, не обращались к базе или платным API.

**Да, для навигации и диагностики. Для полного перечня мест вызовов — не одним запросом к серверу.** Сначала стоит проверить встроенный MCP BSL Language Server, не писать мост и не выбирать язык ядра. Он даёт дерево символов, текст, адреса, прямые связи и замечания. Но утерянную при разрешении неоднозначность нельзя восстановить из списка определений. Если нужно видеть и неразрешённые вызовы, имеет смысл отдельно проверить обход готового дерева bsl-parser, а не создавать грамматику.

## Что именно переиспользуем (К)

| Срез | Свидетельство и условия | Цена интеграции |
|---|---|---|
| bsl-language-server [1] 1266f1ec | LGPL 3, [2] Java 25, [3] зависимости включают bsl-parser 0.41.1, bsl-common-library 0.13.0, mdclasses 0.22.0 и bsl-context 0.11.0 | Отдельный процесс, [4] MCP по stdio по умолчанию. Не нужен HTTP для такого опыта. Управлять корнями, жизненным циклом индекса и версией. |
| bsl-parser v0.41.1 [5] 42dbf8d0 | LGPL 3, [6] Java 21, [7] форк ANTLR 0.5.0 | Встраивание в JVM или отдельный адаптер. Обход, привязка к файлам, разрешение целей и сериализация на потребителе. [8] Пример конфликта runtime при упаковке JMH — не подменять форк обычным runtime без проверки. |
| bsl-common-library v0.13.0 [9] 0e2c0021 | LGPL 3, [10] Java 21, например [11] тип источника конфигурации | Общие типы, не точка входа для получения графа. Не путать с чтением метаданных. |

Версии Java — цели сборки. Из сходства имён не следует зависимость от отдельного bsl-parser-core: [12] BSLTokenizer наследует org.antlr.v4.runtime.Tokenizer. Состав транзитивных зависимостей не сверяли. Для локального пути по коду не требуется запущенная 1С или LLM; это не аудит сетевой активности. ОС, архитектуры, наличие подходящего бинарного релиза, память и время индексации — **?**. Перед поставкой проверить условия LGPL для конкретного способа распространения, комплект лицензий, исходники изменений и права на вложенные данные отдельно (R12).

## От файла до ответа (К)

1. **Рабочая область.** [13] register_workspace_folder → [14] подготовка контекста, отбор файлов с исключениями и populateContext. [15] MDClasses.createSolution при ошибке может уступить место Solution.EMPTY. Успех чтения модуля не доказывает загрузки конфигурации.
2. **Текст.** [16] При перестроении создаётся или обновляется BSLTokenizer; [17] доступны дерево и токены. Корень — [18] file. [19] Тест проверяет токены и границы блока, не разрешение имён.
3. **Символ.** [20] Вычисление дерева → [21] разные диапазоны метода и имени → [22] document_symbols → [23] дерево с range и selectionRange. На имя ставим курсор, за телом идём в [24] symbol_text. Не считать диапазон полным контекстом препроцессора: [25] директивы могут остаться снаружи. [26] Тесты связывают координаты с навигацией, [27] проверяют несколько объявлений по имени и область видимости.
4. **Замечания.** [28] analyze_file → [29] вычислитель → [30] правила и фильтры → [31] код, важность, источник, сообщение, диапазон. При исключении отдельного правила возможны запись в журнал и пустой список. Ноль замечаний не равен успешной проверке платформой. [32] Тест MCP сверяет счётчик, а [33] правило пустого блока имеет [34] тесты координат и настроек.

### Как отличить вызов от текста запроса

Условный контроль: в методе один вызов «Склад.Списать()», такое же написание в комментарии и внутри строкового значения в тексте запроса. Для корректного модуля ожидаем **одно синтаксическое место**, даже если модуль Склад неизвестен.

- [35] Комментарий скрыт, [36] строки выделены лексером. [37] Строковый литерал не разбирается рекурсивно как BSL. Отличаем [38] объявление от [39] оператора вызова и [40] узлов вызова, включая выражения. Считать по месту имени, не дважды по оператору и дочернему узлу.
- Для языка запросов отдельная ветка: [41] обход строк, эвристика распознавания и SDBLTokenizer. [42] Тест фиксирует количество и строки токенов. Это не гарантия восстановления динамически собранного запроса.
- Обратная ловушка: [43] специальный обработчик по строковому имени тоже может попасть в индекс. Ссылка на обработчик не означает немедленного исполнения. Простое исключение всех строк подходит для прямых вызовов, но не для поиска влияния изменения.

### Что теряется между местом и целью

**Индекс.** [44] Посетители дерева собирают вхождения. [45] Для вызова без квалификатора показанная ветка требует метод в текущем дереве. [46] Для составных обращений есть несколько путей; [47] checkCall перебирает типы модулей из конфигурации и учитывает затенение параметром. Без нужных метаданных этот путь может не дать ребра. [48] В тесте с общим модулем проверяется конкретная пара и место ссылки.

**Переход к определению.** [49] Первый успешный поисковик → [50] пустой либо одноэлементный список → [51] definition. Это не перечисление всех тёзок. Даже LSP через этот provider не восстановит потерянные варианты. В [52] ветке Location остаётся диапазон имени; [53] DTO дублирует его в обоих полях, в отличие от LocationLink. За телом нельзя слепо идти по range определения.

**Граф.** [54] Не собранные в Reference вхождения выпадают. [55] Провайдер группирует места по вызывающему или цели; исходящие ограничены [56] методами с исходником. [57] call_hierarchy на месте вызова переходит в документ цели; при отсутствии документа возможны пустые связи даже с найденным элементом. [58] Тесты проверяют в том числе переход между модулями после очистки документов. [59] find_references запрашивает также декларацию — не считать длину списка числом вызовов.

**Адрес для сверки.** [60] item.range указывает на имя объявления, [61] ranges — на места в вызывающем файле. Для incoming это URI элемента вызывающего, для outgoing — URI центрального элемента, не вызываемой цели. [62] Для токена строка с нуля, конец после имени. Сохранять исходные позиции и проверять срез, а не пересчитывать столбец как байты. [63] read может использовать прежний индекс, analyze — перестроить закрытый документ; открытый читается из буфера. Два запроса не образуют атомарного снимка.

## Что проверить для dao1c

Предложение, не утверждённый формат: отдельно фиксировать **место** (ревизия, URI вызывающего, отпечаток фактического текста, диапазон имени, получатель), **ответ сервера** (цель с URI и диапазоном либо пусто) и **кандидатов** с основаниями. Если два модуля экспортируют «Списать», имя даёт двух кандидатов, но не два доказанных вызова. Проверять квалификатор, область и тип. При неизвестном получателе оставить неопределённость; при несовпадении текста не приклеивать старую связь к новому диапазону.

- [R02a](R02-pair.md): bsl-indexer и gyrfalcon остаются кандидатами для поиска по проекту и метаданным. Навигация к методу не доказывает движения регистра, прохождения ветви, подписки или перехвата расширением.
- [R02b](R02-bsl-context.md): наличие зависимости bsl-context не подтверждает доступность метода в конкретной версии и контексте платформы.
- [R02c](R02-rlm-tools-bsl.md): сравнивать с локальным отбором по расходам всего пути. В рассмотренном call_hierarchy сразу обе стороны, без параметра лимита; измерять объём до и после отбора.

### Минимальный опыт для согласования (не проводился)

1. Изолированная локальная копия собственного мини-проекта, без базы. Два общих модуля с одноимённым экспортным методом, вызывающий модуль с двумя обращениями к первому, одним ко второму, неизвестным получателем, комментарием и строкой запроса. Отдельно пустой блок с включённым правилом. Подготовить ручной список мест и целей. Повторить с одними BSL без XML.
2. После разрешения запуска зафиксировать сборку, настройки, исключения и журнал. В свежем процессе зарегистрировать корень, получить символы, текст, определения по ручным позициям, связи в обе стороны и диагностику. Сверить четыре синтаксических места, кратность 2+1, отсутствие ложных мест в строке и комментарии, судьбу неизвестной цели и диапазон замечания. Пропуски графа считать отдельно от ошибок адресации.
3. Сдвинуть строки в копии, включая символ вне BMP перед именем на той же строке; сравнить повторное чтение с чистой индексацией. Записать время, пиковую память, число запросов и байты ответов. Если граф пропускает места, а для задачи они обязательны, следующим отдельным опытом сравнить с обходом дерева bsl-parser. До этого не добавлять второй движок.

[1]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/COPYING.md#L1-L4 "COPYING.md:1"
[2]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/build.gradle.kts#L187-L188 "build.gradle.kts:187"
[3]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/build.gradle.kts#L100-L106 "build.gradle.kts:100"
[4]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/cli/McpCommand.java#L61-L105 "McpCommand.java:61"
[5]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/COPYING.LESSER.md#L1-L4 "COPYING.LESSER.md:1"
[6]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/build.gradle.kts#L71-L72 "build.gradle.kts:71"
[7]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/build.gradle.kts#L52-L58 "build.gradle.kts:52"
[8]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/build.gradle.kts#L362-L368 "build.gradle.kts:362"
[9]: https://github.com/1c-syntax/bsl-common-library/blob/0e2c00212e43d3eef6493ce1e0533a748c6ac62a/LICENCE#L1-L3 "LICENCE:1"
[10]: https://github.com/1c-syntax/bsl-common-library/blob/0e2c00212e43d3eef6493ce1e0533a748c6ac62a/build.gradle.kts#L72-L73 "build.gradle.kts:72"
[11]: https://github.com/1c-syntax/bsl-common-library/blob/0e2c00212e43d3eef6493ce1e0533a748c6ac62a/src/main/java/com/github/_1c_syntax/bsl/types/ConfigurationSource.java#L27 "ConfigurationSource.java:27"
[12]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/java/com/github/_1c_syntax/bsl/parser/BSLTokenizer.java#L24-L39 "BSLTokenizer.java:24"
[13]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/RegisterWorkspaceFolderTool.java#L80-L113 "RegisterWorkspaceFolderTool.java:80"
[14]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/McpWorkspaceBootstrap.java#L238-L250 "McpWorkspaceBootstrap.java:238"
[15]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/ServerContext.java#L1015-L1039 "ServerContext.java:1015"
[16]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/DocumentContext.java#L416-L455 "DocumentContext.java:416"
[17]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/DocumentContext.java#L248-L260 "DocumentContext.java:248"
[18]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLParser.g4#L30 "BSLParser.g4:30"
[19]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/test/java/com/github/_1c_syntax/bsl/parser/BSLTokenizerTest.java#L35-L61 "BSLTokenizerTest.java:35"
[20]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/computer/SymbolTreeComputer.java#L69-L79 "SymbolTreeComputer.java:69"
[21]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/computer/MethodSymbolComputer.java#L250-L259 "MethodSymbolComputer.java:250"
[22]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/DocumentSymbolsTool.java#L79-L84 "DocumentSymbolsTool.java:79"
[23]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/dto/SymbolDto.java#L39-L59 "SymbolDto.java:39"
[24]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/SymbolTextTool.java#L196-L212 "SymbolTextTool.java:196"
[25]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/computer/MethodSymbolComputer.java#L171 "MethodSymbolComputer.java:171"
[26]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/mcp/McpToolsTest.java#L206-L256 "McpToolsTest.java:206"
[27]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/mcp/McpToolsTest.java#L277-L305 "McpToolsTest.java:277"
[28]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/AnalyzeFileTool.java#L71-L80 "AnalyzeFileTool.java:71"
[29]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/DocumentContext.java#L754-L760 "DocumentContext.java:754"
[30]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/diagnostics/DefaultDiagnosticComputer.java#L77-L118 "DefaultDiagnosticComputer.java:77"
[31]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/dto/DiagnosticDto.java#L36-L62 "DiagnosticDto.java:36"
[32]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/mcp/McpToolsTest.java#L157-L163 "McpToolsTest.java:157"
[33]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/diagnostics/EmptyCodeBlockDiagnostic.java#L58-L98 "EmptyCodeBlockDiagnostic.java:58"
[34]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/diagnostics/EmptyCodeBlockDiagnosticTest.java#L41-L87 "EmptyCodeBlockDiagnosticTest.java:41"
[35]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLLexer.g4#L162 "BSLLexer.g4:162"
[36]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLLexer.g4#L214-L217 "BSLLexer.g4:214"
[37]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLParser.g4#L235-L237 "BSLParser.g4:235"
[38]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLParser.g4#L170-L171 "BSLParser.g4:170"
[39]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLParser.g4#L196 "BSLParser.g4:196"
[40]: https://github.com/1c-syntax/bsl-parser/blob/42dbf8d0c01821ff17ab6ccf8de61ed84a107277/src/main/antlr/BSLParser.g4#L268-L275 "BSLParser.g4:268"
[41]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/context/computer/QueryComputer.java#L84-L151 "QueryComputer.java:84"
[42]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/context/computer/QueryComputerTest.java#L35-L54 "QueryComputerTest.java:35"
[43]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndexFiller.java#L340-L354 "ReferenceIndexFiller.java:340"
[44]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndexFiller.java#L211-L219 "ReferenceIndexFiller.java:211"
[45]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndexFiller.java#L315-L324 "ReferenceIndexFiller.java:315"
[46]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndexFiller.java#L273-L311 "ReferenceIndexFiller.java:273"
[47]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndexFiller.java#L402-L413 "ReferenceIndexFiller.java:402"
[48]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndexTest.java#L215-L237 "ReferenceIndexTest.java:215"
[49]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceResolver.java#L53-L60 "ReferenceResolver.java:53"
[50]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/providers/DefinitionProvider.java#L110-L119 "DefinitionProvider.java:110"
[51]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/DefinitionTool.java#L85-L97 "DefinitionTool.java:85"
[52]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/providers/DefinitionProvider.java#L98-L107 "DefinitionProvider.java:98"
[53]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/dto/DefinitionDto.java#L34-L49 "DefinitionDto.java:34"
[54]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/references/ReferenceIndex.java#L193-L199 "ReferenceIndex.java:193"
[55]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/providers/CallHierarchyProvider.java#L108-L151 "CallHierarchyProvider.java:108"
[56]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/providers/CallHierarchyProvider.java#L191-L194 "CallHierarchyProvider.java:191"
[57]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/CallHierarchyTool.java#L96-L123 "CallHierarchyTool.java:96"
[58]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/mcp/McpToolsTest.java#L499-L534 "McpToolsTest.java:499"
[59]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/tools/FindReferencesTool.java#L85-L94 "FindReferencesTool.java:85"
[60]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/dto/CallHierarchyItemDto.java#L38-L51 "CallHierarchyItemDto.java:38"
[61]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/dto/CallDto.java#L35-L49 "CallDto.java:35"
[62]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/utils/Ranges.java#L180-L186 "Ranges.java:180"
[63]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/main/java/com/github/_1c_syntax/bsl/languageserver/mcp/McpDocumentReader.java#L91-L138 "McpDocumentReader.java:91"

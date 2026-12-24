# R04 · От объекта выгрузки до строки BSL и обратно

24.12.2026 · Статический аудит агента dao1c. **К** — файлы открытых тестовых наборов на указанных ревизиях; **?** — не установлено. Нет проверки в Конфигураторе, запуска анализаторов или загрузки в базу.

**Вывод.** В этих деревьях связь даёт сочетание корня конкретного снимка, вида и имени объекта, его XML с UUID и роли файла. Для формы есть ещё один владелец со своим UUID. У объекта и менеджера разные файлы при одном UUID документа. По одному имени файла, UUID без снимка или одной записи ConfigDumpInfo восстановить адрес нельзя.

## Источники и пределы проверки

- **К · B** — 1c-syntax/bsl-language-server, ревизия R02/R03 `1266f1ec`, [LGPL 3][1]. В `src/test/resources/metadata` отдельно смотрели **D** = designer, **S** = subSystemFilter, **A** = borrowedDocumentModules. [Тест A][2] явно задаёт четыре пути. Это соглашение теста, не требование именовать каталоги cf и cfe.
- **К · M** — [зависимость B][3] 1c-syntax/mdclasses v0.22.0, `37138b4a`, [LGPL 3][4]. Смотрели `src/test/resources/ext/designer/mdclasses/src/cf`. В [M][5], [D][6] и [A][7] значения version у MetaDataObject соответственно 2.4, 2.10 и 2.11. Это не номера сборок платформы. Совпадение UUID в M и D не позволяет считать их независимыми подтверждениями или объединять деревья.
- Дата доступа выше, ссылки закреплены на коммитах. Сверены пути, содержимое и строки. Архив M получен частично; для пяти файлов по ссылкам сверено содержимое двух загрузок, весь репозиторий не обследован. **?** Кто и какой командой выгрузил образцы, что менялось вручную, полнота, пригодность к загрузке и отдельные права на данные. Лицензии указаны для репозиториев, не как разрешение распространять примеры. В проект выгрузки не переносились. Проверена иерархическая раскладка; плоский вариант, бинарные поставки и EDT не проверялись.

## Два направления навигации (К)

Пути ниже относительно своего корня. В XML важны узел и пространство имён, а не первый попавшийся Name или буквальный префикс.

| Вход | Как дойти до кода | Что проверить на обратном пути |
|---|---|---|
| A/cf · [документ][8] из Configuration.xml | Document с UUID `22774ae0-9aee-40b9-aefa-89648f3047d8`, Properties/Name = Документ1 → `Documents/Документ1/Ext/` → [ObjectModule.bsl:3][9] (ПередЗаписью) либо [ManagerModule.bsl:1][10] (ОбработкаПолученияДанныхВыбора). | Роль определяет конечный файл. От родителя Ext перейти к соседнему `Documents/Документ1.xml`, сверить вид, имя и членство в Configuration. UUID принадлежит документу, не процедуре. |
| D · [перечень объектов][11] → [Документ1][12] | В [ChildObjects][13] форма дана именем → [Forms/ФормаДокумента.xml][14] (Managed, UUID `875c9efc…`) → под каталогом формы [Ext/Form.xml:8][15] связывает OnWriteAtServer с ПриЗаписиНаСервере → [Ext/Form/Module.bsl:4][16]. | От Module.bsl пройти через Form и Ext к описанию формы, затем через Forms к документу `ce4fb46b…`. Не приписывать процедуру модулю объекта. Для [Ordinary в другом наборе][17] такой маршрут к BSL не подтверждён. |
| D · [общий модуль][18] | UUID `4f304035…` → `CommonModules/КлиентскийОбщийМодуль/Ext/` → [Module.bsl:1][19], экспортная ПередЗаписьюДокумента. | Тот же basename, что у формы, но нет сегмента Form и другой вид владельца. Сверить XML общего модуля, а не искать все Module.bsl по имени процедуры. |

**Контроль отсутствия.** В D у Документ1 найдены три BSL форм, но не ObjectModule и ManagerModule. В M [перечень][20] и [XML][21] ведут к тому же UUID `ce4fb46b…`, а [ObjectModule][22] и [ManagerModule][23] есть, оба по 7 байт (UTF-8 BOM и два CRLF). «Файл не найден в снимке», «есть без кода» и «есть определение» — три разных ответа. Не достраивать D из M.

## Что добавляет ConfigDumpInfo.xml (К)

- В [D][24] указан Hierarchical. У [общего модуля][25] id совпадает с UUID XML; у записи с окончанием .Module — тот же UUID с суффиксом .0 и другое configVersion. [Подписка][26] тоже имеет собственную запись. Это дополнительная сверка имён, идентификаторов и версий частей, не адрес строки.
- В D поиск по всему ConfigDumpInfo не даёт `Document.Документ1`, хотя документ перечислен и XML существует. В A/cf и A/cfe файла ConfigDumpInfo нет. Причина пропусков неизвестна; это не доказывает допустимость такой выгрузки для загрузчика 1С.
- В [S][27] есть документ, форма и часть .Form с id формы плюс .0. Сверены [UUID документа][28] и [UUID формы][29]. Есть [описание интерфейса][30], но в каталоге этой формы нет Module.bsl. Суффикс .0 не означает «здесь BSL». Алгоритм configVersion, свежесть, правила удаления и инкрементальной выгрузки не установлены.

## Где обрывается доказательство

1. **Поиск и тёзки.** В D у документа Synonym пуст; у общего модуля русский текст «Клиентский общий модуль» отличается от Name. Синоним с языком — вход в поиск кандидатов, не ключ пути. Даже внутри одного документа [Реквизит1 шапки][31] и [Реквизит1 табличной части][32] имеют разные UUID и типы. Сохранять цепочку владельцев. Не путать UUID документа с идентификаторами GeneratedType для объекта, ссылки и менеджера.
2. **Подписка не сводится к вызову в тексте.** В D [ПередЗаписьюДокумента][33] задаёт Source/TypeSet = cfg:DocumentObject, Event = BeforeWrite, Handler = CommonModule.КлиентскийОбщийМодуль.ПередЗаписьюДокумента. Последние две части ведут к XML и процедуре из таблицы. В обратную сторону искать Handler и проверять Source: точного имени Документ1 в нём нет. Это кандидат по категории, не доказательство выполнения: у модуля Server=false. Не смешивать с OnWriteAtServer формы.
3. **Расширение.** В A [отдельная конфигурация][34] содержит [заимствованный документ][35]: ObjectBelonging=Adopted, свой UUID `b7dafd0a…`, ExtendedConfigurationObject точно равен UUID документа A/cf. [В модуле объекта][36] есть &После("ПередЗаписью") к методу базы; [в менеджере][37] — экспортная функция. Одинаковый относительный путь не означает замену всего файла. Активность, порядок расширений и результат исполнения неизвестны. A и D не одна конфигурация.
4. **Движения и адреса.** В D [RegisterRecords][38] перечисляет четыре регистра, в том числе накопления. Для [R02a](R02-pair.md) это список направлений проверки, не доказательство расхода: нет строки записи, ветви и подтверждения результата. Для [R03](R03-bsl.md) перед переходом по диапазону сверять снимок, корень, относительный путь, роль и текст. Разрешение одного определения анализатором не исключает других кандидатов; без XML остаётся адрес файла, но не подтверждённая привязка. Нумерация ссылок здесь с единицы, не координаты протокола.

## Минимальный опыт для обсуждения (не проводился)

На своей согласованной тестовой конфигурации отметить по методу объекта, менеджера, формы и общего модуля; сделать тёзок в двух модулях и подписку на запись. Зафиксировать сборку, режим и один полный снимок. В отдельной копии убрать только ConfigDumpInfo, в другой — только XML документа, оставив BSL. Не загружать изменённые копии в базу. Для каждой метки пройти XML → файл:строка → владелец и сравнить с исходным снимком. Критерий: четыре верные роли без слияния тёзок, подписка найдена по источнику и обработчику, пропавшее свидетельство явно отмечено, чужой UUID не подставлен. Это можно совместить с опытом R03 после согласования.

**Дальше — R06:** проверить, что из этих связей действительно возвращают готовые читатели, особенно при неполном XML, и какие неоднозначности скрывают. EDT — отдельный R05 при необходимости. Ни формат внутреннего хранения, ни библиотека не выбраны.

[1]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/COPYING.md#L1-L4
[2]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/java/com/github/_1c_syntax/bsl/languageserver/types/registry/BorrowedDocumentModulesLockTest.java#L89-L94
[3]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/build.gradle.kts#L103
[4]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/LICENCE#L1-L4
[5]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/resources/ext/designer/mdclasses/src/cf/Configuration.xml#L1-L3
[6]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Configuration.xml#L1-L3
[7]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cf/Configuration.xml#L1-L11
[8]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cf/Documents/Документ1.xml#L2-L6
[9]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cf/Documents/Документ1/Ext/ObjectModule.bsl#L3-L8
[10]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cf/Documents/Документ1/Ext/ManagerModule.bsl#L1
[11]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Configuration.xml#L194-L212
[12]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1.xml#L3-L28
[13]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1.xml#L191-L195
[14]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1/Forms/ФормаДокумента.xml#L3-L13
[15]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1/Forms/ФормаДокумента/Ext/Form.xml#L7-L9
[16]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1/Forms/ФормаДокумента/Ext/Form/Module.bsl#L3-L6
[17]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/ordinaryForms/InformationRegisters/РегистрСведений1/Forms/ФормаСписка.xml#L3-L9
[18]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/CommonModules/КлиентскийОбщийМодуль.xml#L3-L16
[19]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/CommonModules/КлиентскийОбщийМодуль/Ext/Module.bsl#L1-L5
[20]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/resources/ext/designer/mdclasses/src/cf/Configuration.xml#L194
[21]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/resources/ext/designer/mdclasses/src/cf/Documents/Документ1.xml#L3-L28
[22]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/resources/ext/designer/mdclasses/src/cf/Documents/Документ1/Ext/ObjectModule.bsl#L1
[23]: https://github.com/1c-syntax/mdclasses/blob/37138b4a56363cef96c4f0a39187aff0f2f85ff7/src/test/resources/ext/designer/mdclasses/src/cf/Documents/Документ1/Ext/ManagerModule.bsl#L1
[24]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/ConfigDumpInfo.xml#L2-L4
[25]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/ConfigDumpInfo.xml#L24-L29
[26]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/ConfigDumpInfo.xml#L35
[27]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/subSystemFilter/ConfigDumpInfo.xml#L15-L17
[28]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/subSystemFilter/Documents/Документ1.xml#L3-L5
[29]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/subSystemFilter/Documents/Документ1/Forms/ФормаДокумента.xml#L3-L13
[30]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/subSystemFilter/Documents/Документ1/Forms/ФормаДокумента/Ext/Form.xml#L1-L4
[31]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1.xml#L80-L87
[32]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1.xml#L206-L220
[33]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/EventSubscriptions/ПередЗаписьюДокумента.xml#L3-L17
[34]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Configuration.xml#L3-L15
[35]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Documents/Документ1.xml#L3-L8
[36]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Documents/Документ1/Ext/ObjectModule.bsl#L3-L7
[37]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/borrowedDocumentModules/cfe/Documents/Документ1/Ext/ManagerModule.bsl#L1
[38]: https://github.com/1c-syntax/bsl-language-server/blob/1266f1ecdb64183e005170a2cdb777ec29df7fd0/src/test/resources/metadata/designer/Documents/Документ1.xml#L57-L65

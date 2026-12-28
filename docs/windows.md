# Windows: карта переноса dao1c

**По умолчанию обновляем только карту.** Сборка приложения и тестов для Windows, включая кросс-компиляцию с Linux, и проверки на Windows — только по явному запросу владельца. Команды ниже приведены для справки.

**Как пользоваться:** при изменении команды, формата файла или запуска процесса проверьте соответствующую строку ниже. При появлении новой зависимости от ОС добавьте ссылку на код, риск и способ проверки. Здесь хранится карта, а не история работ: результаты этапов — в [истории](history.md). Ссылки ведут на файлы, рядом указаны имена функций, чтобы сдвиг строк не ломал навигацию.

**Граница проверки на 26.12.2026:** на Linux с Go 1.27.5 собраны `windows/amd64` CLI и тестовые программы, но не запускались. `platform.List` и `infobase.List` на Windows возвращают ошибки. Приведённые ниже расположения файлов 1С на Windows — кандидаты для проверки, не результаты обследования установки. Опыт [R10a](research/R10a-lab.md) относится к Arch Linux и 1С 8.5.1.1529.

## Локальные проверки разработчика

[scripts/check.sh](../scripts/check.sh) — вспомогательная оболочка Linux, не зависимость приложения. Функция `run` использует `sh`, `mktemp` в `/tmp`, `tail` и `rm`. Для будущей проверки в PowerShell достаточно эквивалентных `go test ./internal/dump` либо `go test -count=1 ./...` и затем `go vet ./...` с проверкой `$LASTEXITCODE` после каждой команды. При переносе оболочки проверить успешный запуск, сохранение кода ошибки и временного журнала для отсутствующего пакета. В этой задаче под Windows не проверялось.

## Оболочка и CLI

Подкоманды и флаги оставляем одинаковыми. Отличаются способ запуска программы, синтаксис переменных окружения и пути. Примеры из корня проекта; PowerShell — план проверки на Windows, а не отчёт о запуске.

| Действие | Bash на Linux | PowerShell на Windows |
|---|---|---|
| Локальный Go, без загрузок | `export GOTOOLCHAIN=local GOPROXY=off` | `$env:GOTOOLCHAIN='local'; $env:GOPROXY='off'` |
| Тесты на текущей ОС | `go test ./...` | `go test ./...` |
| Сборка | `go build -o bin/dao1c ./cmd/dao1c` | `go build -o .\bin\dao1c.exe ./cmd/dao1c` |
| Список платформ | `./bin/dao1c platform list` | `.\bin\dao1c.exe platform list` |
| Код возврата сразу после команды | `echo $?` | `$LASTEXITCODE` |

Пример вызова из каталога с пробелами: `& 'C:\Dev Tools\dao1c.exe' platform list` в PowerShell. Это синтаксис оболочки пользователя, не строка для запуска 1С из Go.

## Где проверять код

| Задача | Точки входа | Что проверить на Windows |
|---|---|---|
| Обнаружение установок | [list_linux.go](../internal/platform/list_linux.go) `List`, `executables`; [list_other.go](../internal/platform/list_other.go); [Candidate](../internal/platform/platform.go) | Сейчас `/opt`, архитектура в пути и биты исполнения. Проверить обе папки Program Files, варианты `1cv8\<версия>\bin`, `1cv8.exe`, `1cv8c.exe`, x86/x64, нестандартные корни. Не выводить архитектуру только из имени папки. При добавлении `list_windows.go` исключить Windows из `!linux`-заглушки, иначе `List` объявится дважды. |
| Информация о платформе | [main.go](../cmd/dao1c/main.go) `selectPlatform`, `showInfo`; [elf.go](../internal/platform/elf.go) `ReadELF` | Сейчас CLI напрямую ожидает ELF. Для PE проверить `Machine` через [debug/pe](https://pkg.go.dev/debug/pe), не путать архитектуру с версией 1С. Сравнить выбор по номеру и пути, проверить регистр, разделители и букву диска. |
| Список баз | [list.go](../internal/infobase/list.go) `List`, `parse`, `connection` | Сейчас проверка `runtime.GOOS` и путь от `$HOME`. На Windows проверить `%APPDATA%\1C\1CEStart\ibases.v8i`, кодировку, BOM, CRLF и общие списки. [os.UserConfigDir](https://pkg.go.dev/os#UserConfigDir) на Windows возвращает `%AppData%`; механическая замена на Linux сломает поиск `~/.1C`. `Folder=/` — группа стартера, не путь ОС. |
| Выбор программы | [plan.go](../internal/launch/plan.go) `Build`, `selectNumber`; [launch.go](../cmd/dao1c/launch.go) `executePlan` | Имена программ проверяются дважды: при выборе и перед запуском. Добавления `.exe` только в поиск недостаточно. Серверный запуск разрешён только для `check`, учебный запрещён. Проверить путь `C:\Базы 1С\Учебная`, отличие от `C:Учебная` и политику для UNC до обращения к сетевой папке. |
| Аргументы и подтверждение | [launch.go](../cmd/dao1c/launch.go) `runLaunch`, `executePlan`; [plan.go](../internal/launch/plan.go) `Build`, `Preview` | Не добавлять shell и ручные кавычки. [exec.Command](https://pkg.go.dev/os/exec#Command) на Windows сериализует аргументы в одну строку. Проверить разбор самой 1С: `/F` с пробелами, кириллицей и завершающим `\`, отдельные `/Lru`, `/VLru_RU`. Разделитель в `/S` — часть синтаксиса 1С, не `filepath.Join`. Проверить ожидание GUI-процесса и его код выхода. |
| Консоль | [base.go](../cmd/dao1c/base.go) `printBases`, `field`; [launch.go](../cmd/dao1c/launch.go) `executePlan` | Проверить отображение и ввод русского имени при подтверждении, отмену, перенаправление вывода, отсутствие путей базы в предпросмотре. Кодировка консоли и кодировка файла — разные проверки. |
| `dump catalogs`, `dump catalog-info` | [inventory.go](../internal/dump/inventory.go) `scanInventory` (общий с общими модулями), [catalog.go](../internal/dump/catalog.go) `Catalogs`, `Catalog`, [dump.go](../cmd/dao1c/dump.go) `listCatalogs`, `showCatalog` | Проверить `filepath.ToSlash`, кириллицу, точный регистр пути и смешанный регистр расширения BSL. Сверить список и карточку, исключение ManagerModule и вложенных форм. Тесты `TestCatalogs`, `TestCatalogsCLI`, `TestCatalog`, `TestCatalogInfoCLI`. |
| `dump common-modules` | [module.go](../internal/dump/module.go) `scanCommonModules`, `CommonModules`, [dump.go](../cmd/dao1c/dump.go) `listCommonModules` | Проверить разделители после `filepath.ToSlash`, кириллицу, точный регистр XML и смешанный регистр расширения BSL. Тесты `TestCommonModules`, `TestCommonModulesCLI`. |
| `dump find` | [source.go](../internal/dump/source.go) `FindLines`, `scanBSL`, [dump.go](../cmd/dao1c/dump.go) `showFileMatches`, `printMatches` | Сверить порядок путей с `/`, кириллицу, расширение `.BSL`, обработку CRLF и отказ без частичного списка. Тесты `TestFindLines`, `TestFindCLI`, `TestFindEscapesPath`. |
| `dump module-find` | [source.go](../internal/dump/source.go) `FindModuleLines`, `scanBSL`, [dump.go](../cmd/dao1c/dump.go) `showMatches` | Проверить передачу одного аргумента с пробелами и метасимволами через PowerShell, регистр кириллицы и номера строк CRLF. Тесты `TestFindModuleLines`, `TestModuleFindCLI`. |
| `dump source` | [source.go](../internal/dump/source.go) `Source`, `readRange`, `scanBSL`, [dump.go](../cmd/dao1c/dump.go) `printSource` | Проверить `fs.ValidPath`, `filepath.IsLocal` и точный выбор из описи с `/`, пробелами и кириллицей. Проверить отказ при другом регистре даже на нечувствительной к регистру ФС, путях с диском, UNC и junction. Тесты `TestSource`, `TestSourceRejectLink`, `TestSourceCLI`. |
| `dump module-source` | [source.go](../internal/dump/source.go) `ModuleSource`, `scanBSL`, [dump.go](../cmd/dao1c/dump.go) `printSource` | Проверить `os.OpenInRoot` с `filepath.FromSlash` и кириллицей, отказ при junction за пределы снимка, BOM, CRLF, номера пустых строк и экранирование в PowerShell. Тесты `TestModuleSource`, `TestModuleSourceCLI`. |
| `dump module-info` | [module.go](../internal/dump/module.go) `CommonModule`, [dump.go](../cmd/dao1c/dump.go) `showModule` | Сверить точное имя с кириллицей, разделители `/` в выводе, фактический регистр имени файла при обходе и смешанный регистр расширения BSL. Проверить отказ для пути вместо имени. Тесты `TestCommonModule`, `TestCommonModuleErrors`, `TestModuleInfoCLI`. |
| `dump modules` | [dump.go](../cmd/dao1c/dump.go) `listModules`, [verify.go](../internal/dump/verify.go) `Modules` | Проверить `filepath.ToSlash` для вложенных путей, порядок после замены разделителей, смешанный регистр `.BsL`, отказ для ссылок и junction без частичного списка. Тесты `TestModules`, `TestModulesRejectLink`, `TestDumpModulesCLI`. |
| Автономный `dump verify` | [main.go](../cmd/dao1c/main.go) `runCLI`, [dump.go](../cmd/dao1c/dump.go) `verifyDump` | Без установки 1С проверить относительный путь с пробелами и кириллицей, абсолютный путь с буквой диска и UNC, коды 0/1/2. Синтетический тест `TestDumpVerifyCLI`, ограничения `dump.Verify` ниже. |
| `check` и файловый `dump` | [протокол R10a](research/R10a-lab.md), [планировщик запуска](../internal/launch/plan.go) | [check.go](../cmd/dao1c/check.go) `runCheck`, `checkResult` относятся только к `check`. Для [dump.go](../cmd/dao1c/dump.go) проверить `dumpRoot` (абсолютный `--out-root`, `EvalSymlinks`, `SameFile`, junction, UNC, отказ внутри базы и Git), `runDump` (права ACL нового каталога), `DumpArgs` (два пути с пробелами), `dumpJournal` (BOM) и [dump.Verify](../internal/dump/verify.go) (`filepath.WalkDir`, `Rel`, регистр расширения, кириллица, длинные пути, отказ для ссылок и junction; тесты `internal/dump/verify_test.go`). Сервер — только `--dry-run`. Перед реальными запусками проверить для `check` `os.MkdirTemp` с `%TEMP%` и `%TMP%`, права доступа, `/Out` с пробелами и кириллицей, закрытие файлов перед передачей 1С, блокировки, кодировку журнала и содержимое выгрузки. Код 0 не заменяет проверку результата. |

## Проверки в порядке возрастания доступа

1. **На Linux, без Windows и 1С** — из корня проекта, в Bash. Подоболочка не изменит целевую ОС последующих команд:

   ```bash
   (
     set -e
     export GOTOOLCHAIN=local GOPROXY=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0
     mkdir -p bin/windows
     go build -o bin/windows/dao1c.exe ./cmd/dao1c
     go test -c -o bin/windows/ ./...
     go list -f '{{.ImportPath}}: {{.IgnoredGoFiles}}' ./...
   )
   ```

   `go test -c` только компилирует. В Windows-сборку не входят [поиск Linux](../internal/platform/list_linux_test.go), [тест ELF](../cmd/dao1c/info_linux_test.go) и [тест списка баз Linux](../cmd/dao1c/base_linux_test.go). У `internal/platform` пока нет тестов для Windows. Проверять также обычным `go test ./...` на Linux.

2. **На Windows без 1С** — запустить тесты нативно. Добавить временное дерево с синтетическим `ibases.v8i`, путями с пробелами и кириллицей; для PE использовать собственную сборку. Проверить [парсер](../internal/infobase/list_test.go), [планы](../internal/launch/plan_test.go) и [подтверждение](../cmd/dao1c/launch_test.go). Первой небольшой задачей достаточно сделать чтение тестового списка по подменённому `%APPDATA%`.
3. **С установленной 1С, без запуска** — после согласования сверить `platform list/info`, `base list/info` и `--dry-run` с конкретными версиями Windows, платформы и стартера. Не сохранять пользовательский список в репозитории.
4. **Только с отдельным разрешением** — испытать оба режима на изолированной файловой базе, подтвердить цель, язык, версию, открытие и закрытие. Не использовать рабочие или сетевые базы.

Справка Go: [условия сборки](https://pkg.go.dev/cmd/go#hdr-Build_constraints), [пути ОС](https://pkg.go.dev/path/filepath). Поведение `exec.Command` и `os.UserConfigDir` сверено также по локальному `go doc` Go 1.27.5. Документация Go не подтверждает расположение файлов или синтаксис ключей конкретной поставки 1С.

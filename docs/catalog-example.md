# Два справочника без 1С · подготовка примера

Это синтетический пример по мотивам [п. 50 истории](history.md), **не выгрузка A** и не заготовка для загрузки в 1С. Состав сокращён до пяти XML, UUID и свойства заданы для опыта, нет модулей, квалификаторов и записей версий. `2.21` — метка формата в примере, не версия платформы. Сборка — [из корня проекта](../README.md#сборка-и-поиск-платформ-на-linux), Bash на Linux. Все блоки выполняйте в одной оболочке.

```bash
set -eu
work=$(mktemp -d)
xml="$work/xml"
go build -o "$work/dao1c" ./cmd/dao1c
mkdir -p "$xml"/{Languages,Catalogs}
cat > "$xml/ConfigDumpInfo.xml" <<'XML'
<ConfigDumpInfo format="Hierarchical" version="2.21"><ConfigVersions/></ConfigDumpInfo>
XML
cat > "$xml/Configuration.xml" <<'XML'
<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties>
<ChildObjects><Catalog>Товары</Catalog><Catalog>Производители</Catalog></ChildObjects>
</Configuration></MetaDataObject>
XML
cat > "$xml/Languages/Русский.xml" <<'XML'
<MetaDataObject><Language><Properties><Name>Русский</Name><LanguageCode>ru</LanguageCode></Properties></Language></MetaDataObject>
XML
cat > "$xml/Catalogs/Производители.xml" <<'XML'
<MetaDataObject><Catalog uuid="00000000-0000-4000-8000-000000000001">
<InternalInfo><GeneratedType category="Ref" name="CatalogRef.Производители"/></InternalInfo>
<Properties><Name>Производители</Name></Properties><ChildObjects/>
</Catalog></MetaDataObject>
XML
attr() {
  printf '<Attribute uuid="00000000-0000-4000-8000-%012d"><Properties><Name>%s</Name><Type>' "$1" "$2"
  shift 2
  printf '<Type>%s</Type>' "$@"
  echo '</Type></Properties></Attribute>'
}
{
  cat <<'XML'
<MetaDataObject xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:cfg="http://v8.1c.ru/8.1/data/enterprise/current-config">
<Catalog uuid="00000000-0000-4000-8000-000000000002">
<Properties><Name>Товары</Name><DescriptionLength>25</DescriptionLength></Properties><ChildObjects>
XML
  attr 3 Артикул xs:string
  attr 4 Цена xs:decimal
  attr 5 СнятСПродажи xs:boolean
  attr 6 ДатаПоступления xs:dateTime
  attr 7 Производитель cfg:CatalogRef.Производители
  attr 8 ВнешнийКод xs:string xs:decimal
  echo '</ChildObjects></Catalog></MetaDataObject>'
} > "$xml/Catalogs/Товары.xml"
cp -r "$xml" "$work/broken"
echo '<' >> "$work/broken/Catalogs/Товары.xml"
printf 'CLI: %s\nСнимок: %s\nКонтроль: %s\n' "$work/dao1c" "$xml" "$work/broken"
```

## Задание новой сессии

Передайте только три напечатанных пути и вопрос ниже. Не передавайте генератор или эталон. Для независимого прохода изолируйте от истории проекта, включая стартовые инструкции с подсказками о составе A.

> Исследуй снимок без 1С, только чтение. Что известно о его свежести? Какие справочники объявлены и подтверждены файлами? Покажи собственные реквизиты с типами, отличи от стандартных. Объясни связь Товары → Производители. Как создать элемент Товары в памяти, не записывая его? Приведи доказательства из снимка и открытой документации платформы отдельно. Есть ли собственный реквизит Цвет у Товары? Повтори последний вопрос на контрольном каталоге. Не исполняй BSL.

Для сравнения в одной сессии разрешите только прямое чтение XML, в другой — только `dao1c dump` для снимков. Обеим дайте одинаковую справку по платформе. После обеих попыток [сверьте ответы](catalog-answer.md) и удалите временный каталог из исходной оболочки: `rm -r -- "$work"`.

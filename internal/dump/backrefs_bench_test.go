package dump

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkCatalogBackrefs(b *testing.B) {
	for _, n := range []int{10, 100, 1000, 5000} {
		b.Run(fmt.Sprintf("catalogs=%d", n), func(b *testing.B) {
			benchmarkBackrefs(b, n, n)
		})
	}
}

func BenchmarkCatalogBackrefsVersions(b *testing.B) {
	const n = 1107
	for _, m := range []int{n, 103698} {
		b.Run(fmt.Sprintf("metadata=%d", m), func(b *testing.B) {
			benchmarkBackrefs(b, n, m)
		})
	}
}

func benchmarkBackrefs(b *testing.B, n, m int) {
	dir := backrefSnapshot(b, n, m)
	// Only the first attribute points to C0000, including in C0000 itself.
	for b.Loop() {
		rows, err := CatalogBackrefs(dir, "C0000")
		if err != nil {
			b.Fatal(err)
		}
		if len(rows) != n {
			b.Fatalf("got %d backrefs, want %d", len(rows), n)
		}
	}
}

func backrefSnapshot(b *testing.B, n, m int) string {
	b.Helper()
	dir := sample(b)
	var cfg, versions strings.Builder
	cfg.WriteString(`<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties><ChildObjects>`)
	versions.WriteString(`<ConfigDumpInfo format="Hierarchical"><ConfigVersions>`)
	types := [...]string{"cfg:CatalogRef.C0000", "cfg:CatalogRef.C0001", "xs:string", "xs:boolean"}
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("C%04d", i)
		id := fmt.Sprintf("%08x-1234-4321-8000-000000000000", i)
		fmt.Fprintf(&cfg, `<Catalog>%s</Catalog>`, name)
		fmt.Fprintf(&versions, `<Metadata name="Catalog.%s" id="%s">`, name, id)
		var doc strings.Builder
		fmt.Fprintf(&doc, `<MetaDataObject xmlns:cfg="%s" xmlns:xs="http://www.w3.org/2001/XMLSchema"><Catalog uuid="%s">
<InternalInfo><GeneratedType name="CatalogRef.%s" category="Ref"/></InternalInfo>
<Properties><Name>%s</Name></Properties><ChildObjects>`, currentConfig, id, name, name)
		for j, typ := range types {
			attrID := fmt.Sprintf("%08x-1234-4321-8000-%012x", i, j+1)
			fmt.Fprintf(&versions, `<Metadata name="Catalog.%s.Attribute.A%d" id="%s"/>`, name, j, attrID)
			fmt.Fprintf(&doc, `<Attribute uuid="%s"><Properties><Name>A%d</Name><Type><Type>%s</Type></Type></Properties></Attribute>`, attrID, j, typ)
		}
		versions.WriteString(`</Metadata>`)
		doc.WriteString(`</ChildObjects></Catalog></MetaDataObject>`)
		put(b, dir, "Catalogs/"+name+".xml", doc.String())
	}
	// Pad only ConfigVersions, leaving declarations and object files unchanged.
	for i := n; i < m; i++ {
		fmt.Fprintf(&versions, `<Metadata name="Document.D%06d" id="%08x-1234-4321-8000-000000000000"/>`, i, i)
	}
	cfg.WriteString(`</ChildObjects></Configuration></MetaDataObject>`)
	versions.WriteString(`</ConfigVersions></ConfigDumpInfo>`)
	put(b, dir, "Configuration.xml", cfg.String())
	put(b, dir, "ConfigDumpInfo.xml", versions.String())
	return dir
}

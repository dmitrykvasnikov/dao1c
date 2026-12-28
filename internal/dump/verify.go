// Package dump checks the structure of hierarchical Designer exports.
package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Summary struct {
	XMLCount     int
	LanguageCode string
}

// Verify parses the XML files actually present. ConfigVersions is not an inventory.
func Verify(dir string) (Summary, error) {
	return verify(dir, scanOptions{})
}

// Modules lists BSL paths in a verified snapshot, without reading BSL contents.
func Modules(dir string) ([]string, error) {
	var paths []string
	_, err := verify(dir, scanOptions{onBSL: func(rel string) {
		paths = append(paths, filepath.ToSlash(rel))
	}})
	if err != nil {
		return nil, err
	}
	slices.Sort(paths)
	return paths, nil
}

type dumpHeader struct {
	XMLName xml.Name `xml:"ConfigDumpInfo"`
	Format  string   `xml:"format,attr"`
}

type configHeader struct {
	XMLName xml.Name `xml:"MetaDataObject"`
	Default string   `xml:"Configuration>Properties>DefaultLanguage"`
}

type versionInfo struct {
	XMLName  xml.Name       `xml:"ConfigDumpInfo"`
	Format   string         `xml:"format,attr"`
	Versions versionRecords `xml:"ConfigVersions>Metadata"`
}

type versionRecords []versionRecord

type versionRecord struct {
	Name     string         `xml:"name,attr"`
	ID       string         `xml:"id,attr"`
	Children versionRecords `xml:"Metadata"`
}

type declarations struct {
	XMLName       xml.Name `xml:"MetaDataObject"`
	Default       string   `xml:"Configuration>Properties>DefaultLanguage"`
	Modules       []string `xml:"Configuration>ChildObjects>CommonModule"`
	Documents     []string `xml:"Configuration>ChildObjects>Document"`
	Subscriptions []string `xml:"Configuration>ChildObjects>EventSubscription"`
	Registers     []string `xml:"Configuration>ChildObjects>AccumulationRegister"`
	Catalogs      []string `xml:"Configuration>ChildObjects>Catalog"`
}

// match searches only the supplied level. A missing record is not a mismatch.
func (records versionRecords) match(path, name, id string) (*versionRecord, error) {
	if !uuid.MatchString(id) {
		return nil, fmt.Errorf("%q: неверный UUID", path)
	}
	var matched *versionRecord
	for i := range records {
		v := &records[i]
		if v.Name != name {
			continue
		}
		if matched != nil {
			return nil, fmt.Errorf("ConfigVersions: повтор записи %q", name)
		}
		if !strings.EqualFold(v.ID, id) {
			return nil, fmt.Errorf("ConfigVersions: несовпадение UUID для %q", name)
		}
		matched = v
	}
	return matched, nil
}

type scanOptions struct {
	onBSL     func(string)
	xmlTarget func(string) any
	cfg       *declarations
	info      *versionInfo
}

func verify(dir string, opts scanOptions) (Summary, error) {
	var info dumpHeader
	var cfg configHeader

	type language struct {
		XMLName xml.Name `xml:"MetaDataObject"`
		Name    string   `xml:"Language>Properties>Name"`
		Code    string   `xml:"Language>Properties>LanguageCode"`
	}
	languages := make(map[string]language)
	var count int
	var haveInfo, haveCfg bool
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%q: ожидался обычный файл", rel)
		}
		ext := filepath.Ext(rel)
		if opts.onBSL != nil && strings.EqualFold(ext, ".bsl") {
			opts.onBSL(rel)
		}
		if !strings.EqualFold(ext, ".xml") {
			return nil
		}
		isLanguage := filepath.Dir(rel) == "Languages"
		var lang language
		var value any = &struct{}{}
		switch {
		case rel == "ConfigDumpInfo.xml":
			value = &info
			if opts.info != nil {
				value = opts.info
			}
			haveInfo = true
		case rel == "Configuration.xml":
			value = &cfg
			if opts.cfg != nil {
				value = opts.cfg
			}
			haveCfg = true
		case isLanguage:
			value = &lang
		case opts.xmlTarget != nil:
			value = opts.xmlTarget(rel)
		}
		if !readDocument(path, value) {
			return fmt.Errorf("%q: файл недоступен, ошибка XML или неожиданный корневой элемент", rel)
		}
		if isLanguage {
			languages[filepath.Base(rel)] = lang
		}
		count++
		return nil
	})
	if err != nil {
		return Summary{}, err
	}
	if opts.info != nil {
		info.Format = opts.info.Format
	}
	if opts.cfg != nil {
		cfg.Default = opts.cfg.Default
	}
	if !haveInfo {
		return Summary{}, errors.New("нет ConfigDumpInfo.xml")
	}
	if info.Format != "Hierarchical" {
		return Summary{}, errors.New("ConfigDumpInfo.xml: ожидается format=Hierarchical")
	}
	if !haveCfg {
		return Summary{}, errors.New("нет Configuration.xml")
	}
	name, ok := strings.CutPrefix(strings.TrimSpace(cfg.Default), "Language.")
	if !ok || name == "" {
		return Summary{}, errors.New("Configuration.xml: ожидается DefaultLanguage вида Language.<имя>")
	}
	// Match only files found under Languages, never open a path taken from XML.
	lang, ok := languages[name+".xml"]
	if !ok {
		return Summary{}, errors.New("в Languages нет XML языка по умолчанию")
	}
	if lang.Name != name || strings.TrimSpace(lang.Code) == "" {
		return Summary{}, errors.New("XML языка по умолчанию: не совпадает Name или пуст LanguageCode")
	}
	return Summary{XMLCount: count, LanguageCode: strings.TrimSpace(lang.Code)}, nil
}

func readDocument(path string, value any) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	d := xml.NewDecoder(f)
	seen := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return seen
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if seen || d.DecodeElement(value, &t) != nil {
				return false
			}
			seen = true
		case xml.CharData:
			text := string(t)
			if !seen {
				text = strings.TrimPrefix(text, "\ufeff")
			}
			if strings.TrimSpace(text) != "" {
				return false
			}
		case xml.Directive:
			return false
		}
	}
}

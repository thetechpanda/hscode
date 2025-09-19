package hscode

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var normalise = regexp.MustCompile("[^A-Za-z0-9 ]")
var splitter = regexp.MustCompile(`\s+`)

//go:embed data/harmonized-system.csv
var codesCSV []byte

//go:embed data/sections.csv
var sectionsCSV []byte

// HSCode: Harmonized Commodity Description and Coding System
type HSCode string

// Sections contains all HS codes sections
var sections = make(map[string]string)

// Definition contains code definition
type Definition struct {
	// Code is the HSCode defined by this struct.
	Code HSCode
	// Section: section code.
	Section string
	// Description: code description.
	Description string
	// Terms: Description, without punctuation split at white spaces.
	Terms []string
	// Parent: HSCode that defines the parent of the code.
	Parent HSCode
	// Canonical: defines whatever the code is an header or a full code.
	Canonical bool
	// Count: codes in the section.
	Count int
}

// codes are all codes, including roots and leafs
var codes = make(map[HSCode]*Definition)

// hierarchy represents all codes hieratically ordered
var hierarchy = make(map[HSCode]map[HSCode][]HSCode)

func hierarchical() {
	tmp := make(map[HSCode][]HSCode)
	for _, code := range HSCodes() {
		if _, ok := tmp[code.Definition().Parent]; !ok {
			tmp[code.Definition().Parent] = make([]HSCode, 0, code.Definition().Parent.Definition().Count)
		}
		tmp[code.Definition().Parent] = append(tmp[code.Definition().Parent], code)
	}
	for _, root := range HSCodesRoots() {
		hierarchy[root] = make(map[HSCode][]HSCode)
	}
	for _, leaf := range HSCodesLeafs() {
		hierarchy[leaf.Definition().Parent][leaf] = tmp[leaf]
	}
}

func init() {
	sectionReader := csv.NewReader(bytes.NewBuffer(sectionsCSV))
	// skips header
	_, _ = sectionReader.Read()
READ_SECTIONS:
	for {
		record, err := sectionReader.Read()
		if err != nil {
			break READ_SECTIONS
		}
		sections[record[0]] = record[1]
	}

	codesReader := csv.NewReader(bytes.NewBuffer(codesCSV))
	// skips header
	_, _ = codesReader.Read()
READ_CODES:
	for {
		record, err := codesReader.Read()
		if err != nil {
			break READ_CODES
		}
		if record[1] == "TOTAL" {
			continue
		}
		code := HSCode(record[1])
		parent := HSCode(record[3])
		if parent == "TOTAL" {
			parent = ""
		}

		terms := splitter.Split(normalise.ReplaceAllString(record[2], ""), -1)
		for i, term := range terms {
			terms[i] = strings.ToLower(term)
		}

		codes[code] = &Definition{
			Section:     record[0],
			Code:        code,
			Description: record[2],
			Terms:       terms,
			Canonical:   len(code) == 6,
			Parent:      parent,
			Count:       0,
		}
	}

	for _, def := range codes {
		if def.Parent == "" {
			continue
		}
		codes[def.Parent].Count += 1
	}

	hierarchical()
}

// Definition returns HSCode definition. returns false if the code is not a valid HSCode.
func (hs HSCode) Definition() (def Definition) {
	if def, ok := codes[hs]; ok {
		return *def
	}
	return def
}

// Canonical is true is the code is a 6 digit HSCode.
func (hs HSCode) Canonical() bool {
	def, ok := codes[hs]
	return ok && def.Canonical
}

// Valid is true is the code is a valid HSCode.
func (hs HSCode) Valid() bool {
	_, ok := codes[hs]
	return ok
}

// Sections returns HSCodes sections.
func Sections() map[string]string {
	return maps.Clone(sections)
}

// HSCodes returns sorted HSCodes.
func HSCodes() (list []HSCode) {
	keys := slices.Collect(maps.Keys(codes))
	slices.Sort(keys)
	for _, key := range keys {
		if key.Canonical() {
			list = append(list, key)
		}
	}
	return list
}

// HSCodesRoots returns sorted HSCode roots, codes without a parent.
func HSCodesRoots() (list []HSCode) {
	keys := slices.Collect(maps.Keys(codes))
	slices.Sort(keys)
	for _, key := range keys {
		if key.Definition().Parent == "" {
			list = append(list, key)
		}
	}
	return list
}

// HSCodesLeafs returns sorted HSCode leafs, codes with a parent and descendents.
func HSCodesLeafs() (list []HSCode) {
	keys := slices.Collect(maps.Keys(codes))
	slices.Sort(keys)
	for _, key := range keys {
		if key.Definition().Parent != "" && key.Definition().Count > 0 {
			list = append(list, key)
		}
	}
	return list
}

// FindOr searches HSCodes with a description that matches any of the terms in argument
func FindOr(terms ...string) (found []HSCode) {
	codes := HSCodes()
	for i, term := range terms {
		terms[i] = strings.ToLower(term)
	}
NEXT:
	for _, code := range codes {
		if def := code.Definition(); def.Code.Valid() {
			for _, term := range terms {
				for _, lookup := range def.Terms {
					if strings.Contains(lookup, term) {
						found = append(found, code)
						continue NEXT
					}
				}
			}
		}
	}
	return found
}

// FindAnd searches HSCodes with a description that matches all of the terms in argument
func FindAnd(terms ...string) (found []HSCode) {
	codes := HSCodes()
	for i, term := range terms {
		terms[i] = strings.ToLower(term)
	}
NEXT:
	for _, code := range codes {
		if def := code.Definition(); code.Valid() {
			for _, term := range terms {
				match := false
				for _, lookup := range def.Terms {
					if strings.Contains(lookup, term) {
						match = true
						break
					}
				}
				if !match {
					continue NEXT
				}
			}
			found = append(found, code)
		}
	}
	return found
}

// Hierarchical returns all codes hierarchically ordered.
func Hierarchical() map[HSCode]map[HSCode][]HSCode {
	return maps.Clone(hierarchy)
}

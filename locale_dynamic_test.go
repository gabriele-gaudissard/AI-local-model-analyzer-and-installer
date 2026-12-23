package main

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDynamicUILocaleCoverage(t *testing.T) {
	missing := map[string]bool{}
	pattern := regexp.MustCompile(`\b(?:tr|status)\('([^']+)'\)`)
	for _, path := range []string{"chat.html", "portable.html"} {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, match := range pattern.FindAllStringSubmatch(string(raw), -1) {
			key := match[1]
			if strings.TrimSpace(key) == "" {
				continue
			}
			for i, code := range languageCodes {
				if strings.TrimSpace(dictionaries[i][key]) == "" {
					missing[key+" ("+code+")"] = true
				}
			}
		}
	}
	if len(missing) > 0 {
		keys := []string{}
		for k := range missing {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		t.Fatalf("Missing dynamic UI translations: %s", strings.Join(keys, ", "))
	}
}

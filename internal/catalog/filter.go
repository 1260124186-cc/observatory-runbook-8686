package catalog

import (
	"example.com/observatory-runbook/internal/model"
	"sort"
	"strings"
)

func SortFilters(i model.Instrument) []string {
	out := append([]string(nil), i.Filters...)
	sort.Strings(out)
	return out
}
func SupportsFilter(i model.Instrument, filter string) bool {
	for _, v := range i.Filters {
		if strings.EqualFold(v, filter) {
			return true
		}
	}
	return false
}

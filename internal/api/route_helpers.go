package api

import (
	"net/url"
	"strings"
)

func pathID(raw string) string { v, _ := url.PathUnescape(strings.TrimSpace(raw)); return v }
func isJSON(rpath string) bool { return strings.HasSuffix(rpath, ".json") || rpath == "" }

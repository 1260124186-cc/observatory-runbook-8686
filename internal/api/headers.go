package api

import "net/http"

func allowMethods(w http.ResponseWriter, methods ...string) {
	w.Header().Set("Allow", joinMethods(methods...))
}
func joinMethods(methods ...string) string {
	out := ""
	for i, m := range methods {
		if i > 0 {
			out += ", "
		}
		out += m
	}
	return out
}

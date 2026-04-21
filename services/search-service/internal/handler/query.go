package handler

import "strings"

func parseBoolQuery(s string) *bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return nil
	}
	if s == "true" || s == "1" {
		b := true
		return &b
	}
	if s == "false" || s == "0" {
		b := false
		return &b
	}
	return nil
}

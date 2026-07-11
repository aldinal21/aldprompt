package service

import (
	"fmt"
	"regexp"
	"strings"
)

var paramRegex = regexp.MustCompile(`\{\{([^}]+)\}\}`)

func ExtractParams(template string) []string {
	matches := paramRegex.FindAllStringSubmatch(template, -1)
	seen := make(map[string]bool)
	var params []string
	for _, m := range matches {
		key := strings.TrimSpace(m[1])
		if !seen[key] {
			seen[key] = true
			params = append(params, key)
		}
	}
	return params
}

func Merge(template string, params map[string]string) string {
	return paramRegex.ReplaceAllStringFunc(template, func(match string) string {
		key := strings.TrimSpace(match[2 : len(match)-2])
		if val, ok := params[key]; ok {
			return val
		}
		return match
	})
}

func MergeToString(template string, params map[string]string) string {
	result := Merge(template, params)
	var missing []string
	for _, p := range ExtractParams(template) {
		if _, ok := params[p]; !ok {
			missing = append(missing, p)
		}
	}
	if len(missing) > 0 {
		result = fmt.Sprintf("[Missing: %s]\n%s", strings.Join(missing, ", "), result)
	}
	return result
}

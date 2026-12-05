package stagehand

import (
	"fmt"
	"regexp"
	"strings"
)

// Variables are substituted locally and never leave the process.
//
// This is the one security property worth stating twice: an instruction like
// "type %password% into the password field" is expanded here, after the model
// (if any) has already chosen the element from a description that never
// contained the value. A password in a prompt is a password in a log.
var placeholder = regexp.MustCompile(`%([A-Za-z0-9_]+)%`)

// expand replaces every %name% with its value. An unknown name is left as it is
// rather than replaced with an empty string, so a typo shows up as a literal in
// the instruction instead of silently typing nothing.
func expand(s string, vars map[string]VariableValue) string {
	if len(vars) == 0 || !strings.Contains(s, "%") {
		return s
	}
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		name := m[1 : len(m)-1]
		v, ok := vars[name]
		if !ok {
			return m
		}
		return fmt.Sprint(v)
	})
}

// placeholderNames lists the names an instruction references, in order. It is
// what a caller uses to check it supplied everything before spending a call.
func placeholderNames(s string) []string {
	matches := placeholder.FindAllStringSubmatch(s, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

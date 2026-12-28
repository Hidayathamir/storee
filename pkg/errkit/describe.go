package errkit

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// SafeText is a description that logs may keep, because it holds no user data.
type SafeText string

var callSite = regexp.MustCompile(`^\w+\.\(\*\w+\)\.\w+$|^\[\d{3}\] `)

// Describe explains an error without its message, which can hold user data. It
// gives the call sites, the HTTP code, the database code, and the Go type.
func Describe(err error) SafeText {
	if err == nil {
		return ""
	}
	var path []string
	for part := range strings.SplitSeq(err.Error(), ":: ") {
		site := strings.TrimSpace(callSite.FindString(part))
		if site != "" && (len(path) == 0 || path[len(path)-1] != site) {
			path = append(path, site)
		}
	}
	root := err
	for next := root; next != nil; {
		root = next
		switch wrapped := next.(type) {
		case interface{ Unwrap() error }:
			next = wrapped.Unwrap()
		case interface{ Unwrap() []error }:
			next = nil
			if all := wrapped.Unwrap(); len(all) > 0 {
				next = all[len(all)-1]
			}
		default:
			next = nil
		}
	}
	text := fmt.Sprintf("operation failed (%T", root)
	var database interface{ SQLState() string }
	if errors.As(err, &database) {
		text += ", SQLSTATE " + database.SQLState()
	}
	text += ")"
	if len(path) > 0 {
		text += " at " + strings.Join(path, " > ")
	}
	return SafeText(text)
}

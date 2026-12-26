package plugin

import "regexp"

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// ValidName is the registry's name rule; a reserved name passes it.
func ValidName(name string) bool { return nameRe.MatchString(name) }

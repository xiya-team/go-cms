package util

import (
	"regexp"
	"strings"
)

// safeOrderColumn matches a plain SQL identifier, optionally table-qualified
// (e.g. "created_at" or "sys_user.created_at"). Anything else is rejected so
// that caller-supplied sort parameters cannot inject SQL into an ORDER BY
// clause built by GORM's raw Order().
var safeOrderColumn = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

// SafeOrderBy builds a validated "<column> <direction>" ORDER BY expression
// from untrusted request input. If the column is not a bare identifier or the
// direction is not ASC/DESC, it falls back to a safe default.
func SafeOrderBy(column, direction string) string {
	if !safeOrderColumn.MatchString(column) {
		return "created_at DESC"
	}
	switch strings.ToUpper(strings.TrimSpace(direction)) {
	case "ASC":
		return column + " ASC"
	case "DESC":
		return column + " DESC"
	default:
		return "created_at DESC"
	}
}

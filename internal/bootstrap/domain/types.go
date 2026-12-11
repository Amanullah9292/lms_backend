package domain

import (
	"fmt"
	"regexp"
	"strings"
)

type AdminID string

var adminIDPattern = regexp.MustCompile(
	`^[A-Za-z0-9][A-Za-z0-9._@+-]{1,126}[A-Za-z0-9]$`,
)

var databaseNamePattern = regexp.MustCompile(
	`^[A-Za-z_][A-Za-z0-9_]{0,62}$`,
)

func ParseAdminID(value string) (AdminID, error) {
	value = strings.TrimSpace(value)

	if !adminIDPattern.MatchString(value) {
		return "", fmt.Errorf(
			"invalid admin ID: use 3-128 characters, begin and end with a letter or digit, and use only letters, digits, '.', '_', '@', '+' or '-'",
		)
	}

	return AdminID(value), nil
}

func ValidateDatabaseName(value string) error {
	if !databaseNamePattern.MatchString(value) {
		return fmt.Errorf(
			"invalid database name %q: use 1-63 letters, digits or underscores, starting with a letter or underscore",
			value,
		)
	}

	return nil
}

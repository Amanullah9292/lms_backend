package application

import "errors"

var (
	// ErrUserNotFound: the user to assign does not exist in identity.
	ErrUserNotFound = errors.New("user not found")

	// ErrCampusNotFound: the campus of the scope does not exist.
	ErrCampusNotFound = errors.New("campus not found")
)

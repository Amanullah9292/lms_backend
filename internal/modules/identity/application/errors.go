package application

import "errors"

// ErrUnauthenticated means the request has no usable identity: the
// token is missing, invalid, expired or blocked, or its user no longer
// exists or is disabled. HTTP maps it to 401 UNAUTHENTICATED.
var ErrUnauthenticated = errors.New("unauthenticated")

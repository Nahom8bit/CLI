package shared

import "errors"

var (
	ErrCancelled  = errors.New("operation cancelled by user")
	ErrPermission = errors.New("permission denied")
	ErrNotFound   = errors.New("file or resource not found")
)

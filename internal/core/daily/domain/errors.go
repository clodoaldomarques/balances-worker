package domain

import "errors"

// ErrInvalidPeriod indicates that the initial date is after the final date.
var ErrInvalidPeriod = errors.New("invalid balance period: initial date is after final date")

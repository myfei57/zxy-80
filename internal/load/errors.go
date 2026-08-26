package load

import "errors"

// ErrBreakerNotClosed signals that load adjustment was attempted before the
// unit's breaker was closed, i.e. before the set was actually paralleled.
var ErrBreakerNotClosed = errors.New("breaker not closed")

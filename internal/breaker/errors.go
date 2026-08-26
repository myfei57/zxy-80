package breaker

import "errors"

var ErrCloseInterlock = errors.New("breaker close interlock is engaged")

var ErrLubeLatch = errors.New("lube latch is engaged")

var ErrBreakerNotClosed = errors.New("breaker is not closed")

var ErrSyncNotDurable = errors.New("sync state is not persisted; close is blocked until the sync state is durable")

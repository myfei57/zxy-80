package sync

import "errors"

var ErrSyncNotDurable = errors.New("sync state is not durable")

var ErrBusNotReady = errors.New("sync bus is not ready")

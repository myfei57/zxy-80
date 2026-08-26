package breaker

import "errors"

var ErrCloseInterlock = errors.New("breaker close interlock is engaged")

var ErrLubeLatch = errors.New("lube latch is engaged")

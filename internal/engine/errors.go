package engine

import "errors"

// ErrLubeNotEstablished is returned when an engine start is attempted before
// lubricating oil pressure has been established. Spinning the bearings under
// those conditions causes dry running, abnormal head noise and accelerated
// bearing wear, so the start must be refused.
var ErrLubeNotEstablished = errors.New("lube oil pressure not established before engine start")

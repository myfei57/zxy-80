package avr

import "errors"

// ErrBreakerStillClosed is returned when de-excitation is requested while the
// generator breaker is still closed. Removing excitation while the unit
// remains tied to the bus drives the machine into an unexcited, load-carrying
// state and produces abnormal stator current, so the breaker must be opened
// first.
var ErrBreakerStillClosed = errors.New("breaker still closed; de-excitation blocked until breaker opens")

package gov

import "errors"

var ErrFreqNotConfirmed = errors.New("frequency difference is not confirmed")

var ErrTargetOutOfRange = errors.New("target frequency out of range")

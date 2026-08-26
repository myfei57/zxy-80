package lube

import "errors"

const PressureMinimum = 300

var ErrPressureNotEstablished = errors.New("lube pressure not established")

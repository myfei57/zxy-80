package gov

import "errors"

var ErrTargetOutOfRange = errors.New("target frequency out of range")

// ErrFreqNotConfirmed 表示频率差尚未确认即尝试调速。
// 调速器是同期并车的执行端，必须在 sync.FreqConfirmed 放行后才能动作，
// 否则会在频率差未建立时强行拉/降速，导致并车失败、断路器反复合分。
var ErrFreqNotConfirmed = errors.New("governor adjust blocked: frequency difference not confirmed")


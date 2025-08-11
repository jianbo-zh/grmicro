package biz

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrPasswdWrong         = errors.New("incorrect password")
	ErrProfitRatioOverflow = errors.New("profit ratio overflow")
)

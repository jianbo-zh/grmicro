package conf

import "time"

const (
	CarAliveDuration          = 2 * time.Second
	CarConnectIdleMaxDuration = 60 * time.Second
)

var (
	Version = "1.0.0"
)

package biz

import "time"

type GpsLoc struct {
	WgsLon float64
	WgsLat float64
}

type CarMoving struct {
	IsMoving bool
	ChangeTs time.Time
	Mileage  float64
	Power    float64
}

type CarPower struct {
	InitSoc   int
	CurrSoc   int
	CurrTimes int
}

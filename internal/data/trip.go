package data

import "time"

const DateTimeLayout = "2006-01-02 15:04:05"

// Trip represents a cleaned taxi trip record used by the project pipeline.
type Trip struct {
	PickupDatetime   time.Time
	DropoffDatetime  time.Time
	PassengerCount   int
	TripDistance     float64
	PickupLongitude  float64
	PickupLatitude   float64
	DropoffLongitude float64
	DropoffLatitude  float64
	RateCodeID       int
	FareAmount       float64
	TotalAmount      float64
	DurationMin      float64
	Hour             int
	Weekday          int
	AvgSpeedMPH      float64
}

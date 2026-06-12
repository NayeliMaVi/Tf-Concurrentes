package data

import (
	"strconv"
	"time"
)

const expectedColumnCount = 19

// ParseAndCleanRecord parses one raw CSV record and applies quality rules.
func ParseAndCleanRecord(record []string) (Trip, string, bool) {
	if len(record) != expectedColumnCount {
		return Trip{}, "invalid_columns", false
	}

	pickupDatetime, err := time.Parse(DateTimeLayout, record[1])
	if err != nil {
		return Trip{}, "invalid_date", false
	}

	dropoffDatetime, err := time.Parse(DateTimeLayout, record[2])
	if err != nil {
		return Trip{}, "invalid_date", false
	}

	passengerCount, err := strconv.Atoi(record[3])
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	tripDistance, err := strconv.ParseFloat(record[4], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	pickupLongitude, err := strconv.ParseFloat(record[5], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	pickupLatitude, err := strconv.ParseFloat(record[6], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	rateCodeID, err := strconv.Atoi(record[7])
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	dropoffLongitude, err := strconv.ParseFloat(record[9], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	dropoffLatitude, err := strconv.ParseFloat(record[10], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	fareAmount, err := strconv.ParseFloat(record[12], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	totalAmount, err := strconv.ParseFloat(record[18], 64)
	if err != nil {
		return Trip{}, "invalid_parse", false
	}

	if !dropoffDatetime.After(pickupDatetime) {
		return Trip{}, "invalid_date", false
	}

	durationMin := dropoffDatetime.Sub(pickupDatetime).Minutes()
	if durationMin < 1 || durationMin > 180 {
		return Trip{}, "invalid_duration", false
	}

	if passengerCount < 1 || passengerCount > 6 {
		return Trip{}, "invalid_passenger_count", false
	}

	if tripDistance <= 0 || tripDistance > 100 {
		return Trip{}, "invalid_distance", false
	}

	if !validLatitude(pickupLatitude) || !validLatitude(dropoffLatitude) ||
		!validLongitude(pickupLongitude) || !validLongitude(dropoffLongitude) {
		return Trip{}, "invalid_coordinates", false
	}

	if fareAmount <= 0 || totalAmount <= 0 {
		return Trip{}, "invalid_amount", false
	}

	avgSpeedMPH := tripDistance / (durationMin / 60)
	if avgSpeedMPH < 0.5 || avgSpeedMPH > 80 {
		return Trip{}, "invalid_speed", false
	}

	return Trip{
		PickupDatetime:   pickupDatetime,
		DropoffDatetime:  dropoffDatetime,
		PassengerCount:   passengerCount,
		TripDistance:     tripDistance,
		PickupLongitude:  pickupLongitude,
		PickupLatitude:   pickupLatitude,
		DropoffLongitude: dropoffLongitude,
		DropoffLatitude:  dropoffLatitude,
		RateCodeID:       rateCodeID,
		FareAmount:       fareAmount,
		TotalAmount:      totalAmount,
		DurationMin:      durationMin,
		Hour:             pickupDatetime.Hour(),
		Weekday:          int(pickupDatetime.Weekday()),
		AvgSpeedMPH:      avgSpeedMPH,
	}, "", true
}

func validLatitude(value float64) bool {
	return value >= 40.50 && value <= 41.00
}

func validLongitude(value float64) bool {
	return value >= -74.30 && value <= -73.70
}

// ValidateTrip keeps the original public helper available for simple checks.
func ValidateTrip(trip Trip) bool {
	return trip.PassengerCount >= 1 &&
		trip.PassengerCount <= 6 &&
		trip.TripDistance > 0 &&
		trip.TripDistance <= 100 &&
		validLatitude(trip.PickupLatitude) &&
		validLatitude(trip.DropoffLatitude) &&
		validLongitude(trip.PickupLongitude) &&
		validLongitude(trip.DropoffLongitude) &&
		trip.FareAmount > 0 &&
		trip.TotalAmount > 0 &&
		trip.DurationMin >= 1 &&
		trip.DurationMin <= 180 &&
		trip.AvgSpeedMPH >= 0.5 &&
		trip.AvgSpeedMPH <= 80
}

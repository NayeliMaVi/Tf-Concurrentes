package data

// CleaningStats stores counters for the CSV cleaning pipeline.
type CleaningStats struct {
	RowsRead              int `json:"rows_read"`
	RowsValid             int `json:"rows_valid"`
	RowsInvalid           int `json:"rows_invalid"`
	InvalidColumns        int `json:"invalid_columns"`
	InvalidParse          int `json:"invalid_parse"`
	InvalidDate           int `json:"invalid_date"`
	InvalidDuration       int `json:"invalid_duration"`
	InvalidPassengerCount int `json:"invalid_passenger_count"`
	InvalidDistance       int `json:"invalid_distance"`
	InvalidCoordinates    int `json:"invalid_coordinates"`
	InvalidAmount         int `json:"invalid_amount"`
	InvalidSpeed          int `json:"invalid_speed"`
}

// NewCleaningStats creates empty cleaning statistics.
func NewCleaningStats() CleaningStats {
	return CleaningStats{}
}

func (stats *CleaningStats) Add(other CleaningStats) {
	stats.RowsRead += other.RowsRead
	stats.RowsValid += other.RowsValid
	stats.RowsInvalid += other.RowsInvalid
	stats.InvalidColumns += other.InvalidColumns
	stats.InvalidParse += other.InvalidParse
	stats.InvalidDate += other.InvalidDate
	stats.InvalidDuration += other.InvalidDuration
	stats.InvalidPassengerCount += other.InvalidPassengerCount
	stats.InvalidDistance += other.InvalidDistance
	stats.InvalidCoordinates += other.InvalidCoordinates
	stats.InvalidAmount += other.InvalidAmount
	stats.InvalidSpeed += other.InvalidSpeed
}

func (stats *CleaningStats) AddInvalid(reason string) {
	stats.RowsInvalid++

	switch reason {
	case "invalid_columns":
		stats.InvalidColumns++
	case "invalid_parse":
		stats.InvalidParse++
	case "invalid_date":
		stats.InvalidDate++
	case "invalid_duration":
		stats.InvalidDuration++
	case "invalid_passenger_count":
		stats.InvalidPassengerCount++
	case "invalid_distance":
		stats.InvalidDistance++
	case "invalid_coordinates":
		stats.InvalidCoordinates++
	case "invalid_amount":
		stats.InvalidAmount++
	case "invalid_speed":
		stats.InvalidSpeed++
	}
}

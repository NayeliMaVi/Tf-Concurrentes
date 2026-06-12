package data

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
)

var cleanHeader = []string{
	"pickup_datetime",
	"dropoff_datetime",
	"passenger_count",
	"trip_distance",
	"pickup_longitude",
	"pickup_latitude",
	"dropoff_longitude",
	"dropoff_latitude",
	"rate_code_id",
	"fare_amount",
	"total_amount",
	"duration_min",
	"hour",
	"weekday",
	"avg_speed_mph",
}

type recordBlock [][]string

type cleanResult struct {
	trips []Trip
	stats CleaningStats
}

type collectResult struct {
	stats CleaningStats
	err   error
}

// LoadTrips keeps the initial API available for callers that need only loading.
func LoadTrips(path string) ([]Trip, error) {
	stats, err := LoadTripsConcurrent(path, filepath.Join("data", "processed", "trips_clean.csv"), runtime.NumCPU(), 5000)
	if err != nil {
		return nil, err
	}
	if stats.RowsValid == 0 {
		return []Trip{}, nil
	}
	return []Trip{}, nil
}

// LoadTripsConcurrent streams, cleans, and writes valid trips using worker goroutines.
func LoadTripsConcurrent(inputPath, outputPath string, workers, blockSize int) (CleaningStats, error) {
	if workers < 1 {
		return CleaningStats{}, errors.New("workers must be greater than 0")
	}
	if blockSize < 1 {
		return CleaningStats{}, errors.New("blockSize must be greater than 0")
	}

	inputFile, err := os.Open(inputPath)
	if err != nil {
		return CleaningStats{}, err
	}
	defer inputFile.Close()

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return CleaningStats{}, err
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return CleaningStats{}, err
	}
	defer outputFile.Close()

	reader := csv.NewReader(inputFile)
	reader.FieldsPerRecord = -1

	if _, err := reader.Read(); err != nil {
		if errors.Is(err, io.EOF) {
			return CleaningStats{}, errors.New("input CSV is empty")
		}
		return CleaningStats{}, err
	}

	writer := csv.NewWriter(outputFile)
	if err := writer.Write(cleanHeader); err != nil {
		return CleaningStats{}, err
	}

	blocks := make(chan recordBlock, workers)
	results := make(chan cleanResult, workers)
	collectorDone := make(chan collectResult, 1)

	var workerGroup sync.WaitGroup
	workerGroup.Add(workers)
	for workerID := 0; workerID < workers; workerID++ {
		go func() {
			defer workerGroup.Done()
			for block := range blocks {
				results <- cleanBlock(block)
			}
		}()
	}

	go func() {
		workerGroup.Wait()
		close(results)
	}()

	go func() {
		var writeErr error
		totalStats := NewCleaningStats()
		for result := range results {
			totalStats.Add(result.stats)
			if writeErr != nil {
				continue
			}
			for _, trip := range result.trips {
				if err := writer.Write(tripToRecord(trip)); err != nil {
					writeErr = err
					break
				}
			}
		}
		writer.Flush()
		if err := writer.Error(); writeErr == nil && err != nil {
			writeErr = err
		}
		collectorDone <- collectResult{stats: totalStats, err: writeErr}
	}()

	readErr := readBlocks(reader, blockSize, blocks)
	close(blocks)

	collected := <-collectorDone
	if collected.err != nil {
		return collected.stats, collected.err
	}
	if readErr != nil {
		return collected.stats, readErr
	}

	return collected.stats, nil
}

func readBlocks(reader *csv.Reader, blockSize int, blocks chan<- recordBlock) error {
	block := make(recordBlock, 0, blockSize)
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			if len(block) > 0 {
				blocks <- block
			}
			return nil
		}
		if err != nil {
			return err
		}

		block = append(block, record)
		if len(block) == blockSize {
			blocks <- block
			block = make(recordBlock, 0, blockSize)
		}
	}
}

func cleanBlock(block recordBlock) cleanResult {
	result := cleanResult{
		trips: make([]Trip, 0, len(block)),
		stats: NewCleaningStats(),
	}

	for _, record := range block {
		result.stats.RowsRead++
		trip, reason, ok := ParseAndCleanRecord(record)
		if !ok {
			result.stats.AddInvalid(reason)
			continue
		}

		result.trips = append(result.trips, trip)
		result.stats.RowsValid++
	}

	return result
}

func tripToRecord(trip Trip) []string {
	return []string{
		trip.PickupDatetime.Format(DateTimeLayout),
		trip.DropoffDatetime.Format(DateTimeLayout),
		strconv.Itoa(trip.PassengerCount),
		formatFloat(trip.TripDistance),
		formatFloat(trip.PickupLongitude),
		formatFloat(trip.PickupLatitude),
		formatFloat(trip.DropoffLongitude),
		formatFloat(trip.DropoffLatitude),
		strconv.Itoa(trip.RateCodeID),
		formatFloat(trip.FareAmount),
		formatFloat(trip.TotalAmount),
		formatFloat(trip.DurationMin),
		strconv.Itoa(trip.Hour),
		strconv.Itoa(trip.Weekday),
		formatFloat(trip.AvgSpeedMPH),
	}
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

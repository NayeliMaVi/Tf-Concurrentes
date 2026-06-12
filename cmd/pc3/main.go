package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"tf-concu/internal/data"
)

const cleaningSummaryPath = "evidence/cleaning_summary.json"

type cleaningSummary struct {
	InputPath  string             `json:"input_path"`
	OutputPath string             `json:"output_path"`
	Workers    int                `json:"workers"`
	BlockSize  int                `json:"block_size"`
	Stats      data.CleaningStats `json:"stats"`
}

func main() {
	inputPath := flag.String("input", "data/raw/yellow_tripdata_2015-01.csv", "raw input CSV path")
	outputPath := flag.String("output", "data/processed/trips_clean.csv", "clean output CSV path")
	workers := flag.Int("workers", runtime.NumCPU(), "number of cleaning workers")
	blockSize := flag.Int("block-size", 5000, "records per processing block")
	flag.Parse()

	fmt.Println("TF-concu")
	fmt.Println("Entregable 1 / PC3")
	fmt.Println("rutas: data/raw, data/processed, evidence")
	fmt.Println()

	stats, err := data.LoadTripsConcurrent(*inputPath, *outputPath, *workers, *blockSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error cleaning CSV: %v\n", err)
		os.Exit(1)
	}

	summary := cleaningSummary{
		InputPath:  *inputPath,
		OutputPath: *outputPath,
		Workers:    *workers,
		BlockSize:  *blockSize,
		Stats:      stats,
	}

	if err := writeCleaningSummary(cleaningSummaryPath, summary); err != nil {
		fmt.Fprintf(os.Stderr, "error writing cleaning summary: %v\n", err)
		os.Exit(1)
	}

	printSummary(summary)
}

func writeCleaningSummary(path string, summary cleaningSummary) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(summary)
}

func printSummary(summary cleaningSummary) {
	stats := summary.Stats

	fmt.Println("Cleaning summary")
	fmt.Printf("  Input: %s\n", summary.InputPath)
	fmt.Printf("  Output: %s\n", summary.OutputPath)
	fmt.Printf("  Workers: %d\n", summary.Workers)
	fmt.Printf("  Block size: %d\n", summary.BlockSize)
	fmt.Printf("  Rows read: %d\n", stats.RowsRead)
	fmt.Printf("  Rows valid: %d\n", stats.RowsValid)
	fmt.Printf("  Rows invalid: %d\n", stats.RowsInvalid)
	fmt.Println()

	fmt.Println("Invalid rows by reason")
	fmt.Printf("  invalid_columns: %d\n", stats.InvalidColumns)
	fmt.Printf("  invalid_parse: %d\n", stats.InvalidParse)
	fmt.Printf("  invalid_date: %d\n", stats.InvalidDate)
	fmt.Printf("  invalid_duration: %d\n", stats.InvalidDuration)
	fmt.Printf("  invalid_passenger_count: %d\n", stats.InvalidPassengerCount)
	fmt.Printf("  invalid_distance: %d\n", stats.InvalidDistance)
	fmt.Printf("  invalid_coordinates: %d\n", stats.InvalidCoordinates)
	fmt.Printf("  invalid_amount: %d\n", stats.InvalidAmount)
	fmt.Printf("  invalid_speed: %d\n", stats.InvalidSpeed)
	fmt.Println()

	fmt.Printf("Evidence: %s\n", cleaningSummaryPath)
}

package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

type ExperimentTracker struct {
	mu           sync.Mutex
	StartTime    time.Time
	
	BytesByCategory map[string]int64
	
	MaxRound int32
	
	NumVertices int32
	NumEdges    int32
    Alpha       float64
}

var Tracker *ExperimentTracker

func InitTracker(n, m int32, alpha float64) {
	Tracker = &ExperimentTracker{
		BytesByCategory: make(map[string]int64),
		MaxRound:        0,
		NumVertices:     n,
		NumEdges:        m,
        Alpha:           alpha,
		StartTime:       time.Now(),
	}
}

// AddBytes records simulated network traffic.
func (et *ExperimentTracker) AddBytes(category string, bytes int64) {
	et.mu.Lock()
	defer et.mu.Unlock()
	et.BytesByCategory[category] += bytes
}

// UpdateMaxRound keeps track of the highest phase reached by any node.
func (et *ExperimentTracker) UpdateMaxRound(round int32) {
	et.mu.Lock()
	defer et.mu.Unlock()
	if round > et.MaxRound {
		et.MaxRound = round
	}
}

// SaveResults appends the results to a CSV file.
func (et *ExperimentTracker) SaveResults(filename string, computedWeight int, expectedWeight int, weightDiff float64, passed int) error {
	et.mu.Lock()
	defer et.mu.Unlock()

	totalDuration := time.Since(et.StartTime)
	totalBytes := int64(0)
	for _, b := range et.BytesByCategory {
		totalBytes += b
	}

	// Check if file exists to write header
	fileExists := false
	if _, err := os.Stat(filename); err == nil {
		fileExists = true
	}

	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	// Header
	if !fileExists {
		header := []string{
			"Timestamp",
			"Vertices",
			"Edges",
			"Alpha",
			"Total_Time_ms",
			"Total_Bytes",
			"Bytes_Upward",   // Children to Parents
			"Bytes_Downward", // Parents to Children
			"Total_Rounds",
			"Computed_Weight",
			"Expected_Weight",
			"Weight_Diff",
			"Correctness_PassFail",
		}
		writer.Write(header)
	}

	// Data
	record := []string{
		time.Now().Format(time.RFC3339),
		strconv.Itoa(int(et.NumVertices)),
		strconv.Itoa(int(et.NumEdges)),
        fmt.Sprintf("%.2f", et.Alpha),
		fmt.Sprintf("%d", totalDuration.Milliseconds()),
		fmt.Sprintf("%d", totalBytes),
		fmt.Sprintf("%d", et.BytesByCategory["Upward"]),
		fmt.Sprintf("%d", et.BytesByCategory["Downward"]),
		strconv.Itoa(int(et.MaxRound)),
		strconv.Itoa(computedWeight),
		strconv.Itoa(expectedWeight),
		fmt.Sprintf("%.4f", weightDiff),
		strconv.Itoa(passed),
	}

	return writer.Write(record)
}
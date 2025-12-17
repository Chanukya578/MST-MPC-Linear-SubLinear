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
	
	PhaseTimings map[string]time.Duration
	Phasestarts  map[string]time.Time
	
	BytesByCategory map[string]int64
	
	RoundsByPhase map[string]int
	
	NumVertices int
	NumEdges    int
}

var Tracker *ExperimentTracker

// InitTracker initializes the global tracker.
func InitTracker(n, m int) {
	Tracker = &ExperimentTracker{
		PhaseTimings:    make(map[string]time.Duration),
		Phasestarts:     make(map[string]time.Time),
		BytesByCategory: make(map[string]int64),
		RoundsByPhase:   make(map[string]int),
		NumVertices:     n,
		NumEdges:        m,
		StartTime:       time.Now(),
	}
}

func (et *ExperimentTracker) StartPhase(name string) {
	et.mu.Lock()
	defer et.mu.Unlock()
	et.Phasestarts[name] = time.Now()
}

func (et *ExperimentTracker) EndPhase(name string) {
	et.mu.Lock()
	defer et.mu.Unlock()
	if start, ok := et.Phasestarts[name]; ok {
		duration := time.Since(start)
		// Accumulate time if this phase runs multiple times
		et.PhaseTimings[name] += duration
	}
}

// AddBytes records simulated network traffic for a specific category.
func (et *ExperimentTracker) AddBytes(category string, bytes int64) {
	et.mu.Lock()
	defer et.mu.Unlock()
	et.BytesByCategory[category] += bytes
}

// IncrementPhaseRounds records logical MPC rounds for a specific phase.
func (et *ExperimentTracker) IncrementPhaseRounds(phase string, count int) {
	et.mu.Lock()
	defer et.mu.Unlock()
	et.RoundsByPhase[phase] += count
}

// SaveResults appends the results to a CSV file.
func (et *ExperimentTracker) SaveResults(filename string) error {
	et.mu.Lock()
	defer et.mu.Unlock()

	totalDuration := time.Since(et.StartTime)
	totalBytes := int64(0)
	for _, b := range et.BytesByCategory {
		totalBytes += b
	}
	
	totalRounds := 0
	for _, r := range et.RoundsByPhase {
		totalRounds += r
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
			"Total_Time_ms",
			"Sketch_Compute_Time_ms", 
			"Forest_Compute_Time_ms", 
			"MST_Find_Time_ms",       
			"Sketch_Bytes",           
			"Forest_Bytes",           
			"MST_Edge_Bytes",         
			"Total_Bytes",
			"Rounds_Sketch",
			"Rounds_Forest",
			"Rounds_MST",
			"Total_Rounds",
		}
		writer.Write(header)
	}

	// Data
	record := []string{
		time.Now().Format(time.RFC3339),
		strconv.Itoa(et.NumVertices),
		strconv.Itoa(et.NumEdges),
		fmt.Sprintf("%d", totalDuration.Milliseconds()),
		fmt.Sprintf("%d", et.PhaseTimings["Sketching"].Milliseconds()),
		fmt.Sprintf("%d", et.PhaseTimings["ForestComputation"].Milliseconds()),
		fmt.Sprintf("%d", et.PhaseTimings["MSTFinding"].Milliseconds()),
		fmt.Sprintf("%d", et.BytesByCategory["Sketch"]),
		fmt.Sprintf("%d", et.BytesByCategory["Forest"]),
		fmt.Sprintf("%d", et.BytesByCategory["MSTEdges"]),
		fmt.Sprintf("%d", totalBytes),
		strconv.Itoa(et.RoundsByPhase["Sketch"]),
		strconv.Itoa(et.RoundsByPhase["Forest"]),
		strconv.Itoa(et.RoundsByPhase["MST"]),
		strconv.Itoa(totalRounds),
	}

	return writer.Write(record)
}

// --- Size Estimation Helpers ---

// EstimateSketchMapSize estimates bytes for map[Vertex]*VertexSketch
func EstimateSketchMapSize(sketches map[Vertex]*VertexSketch) int64 {
	if len(sketches) == 0 {
		return 0
	}
	// Overhead per map entry + Vertex(8 bytes) + Pointer(8 bytes)
	const mapEntryOverhead = 24 
	
	var totalSize int64
	
	// Sample one sketch to get size (assuming all are same dimensions)
	var sampleSketchSize int64
	for _, s := range sketches {
		if s != nil && len(s.XORs) > 0 {
			rows := len(s.XORs)
			cols := len(s.XORs[0])
			// 8 bytes per uint64
			sampleSketchSize = int64(rows * cols * 8) 
			// Slice overheads
			sampleSketchSize += int64(rows * 24) 
		}
		break
	}

	totalSize = int64(len(sketches)) * (mapEntryOverhead + sampleSketchSize)
	return totalSize
}

// EstimateForestSize estimates bytes for DisjointSet (map[Vertex]Vertex)
func EstimateForestSize(ds *DisjointSet) int64 {
	if ds == nil || ds.parent == nil {
		return 0
	}
	// Vertex(8) + Vertex(8) + overhead per entry
	return int64(len(ds.parent) * (8 + 8 + 16))
}

// EstimateEdgesSize estimates bytes for []Edge
func EstimateEdgesSize(edges []Edge) int64 {
	// Edge: U(8) + V(8) + Weight(8) + RandomID(8) = 32 bytes
	return int64(len(edges) * 32)
}
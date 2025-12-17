package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	log.Printf("\n--- MST Algorithm ---\n")

	// get the filepath argument
	if len(os.Args) < 2 {
		log.Fatal("Error: Provide a graph file as an argument.\nUsage: go run . graph.txt")
	}
	filepath := os.Args[1] // graph.txt
	log.Printf("Loading graph from '%s'...", filepath)

	// load the graph from the filepath
	g, err := LoadGraphFromFile(filepath)
	if err != nil {
		log.Fatalf("Failed to load graph: %v", err)
	}
	log.Printf("Graph has %d vertices and %d edges.", len(g.Vertices), len(g.Edges))

	// run the full MST algo and print results
	finalMST := FindMST(g)

	// Save Analysis
	err = Tracker.SaveResults("results.csv")
	if err != nil {
		log.Printf("Warning: Failed to save analysis results: %v", err)
	} else {
		log.Println("Analysis metrics saved to 'results.csv'.")
	}

	fmt.Printf("\n--- Go Parallel MST result (near-linear MPC simulation) ---\n")
	fmt.Printf("Found %d edges in the MSF\n", len(finalMST))
	var totalWeight float64
	for _, edge := range finalMST {
		totalWeight += edge.Weight
	}
	fmt.Printf("Total MSF Weight: %.2f\n", totalWeight)
	fmt.Printf("Total Analysis Time: %d ms\n", time.Since(Tracker.StartTime).Milliseconds())

	// Calculate total bytes from the granular map
	var totalBytes int64
	for _, b := range Tracker.BytesByCategory {
		totalBytes += b
	}
	fmt.Printf("Total Data Transferred (est): %d bytes\n", totalBytes)

	var totalRounds int
	for _, r := range Tracker.RoundsByPhase {
		totalRounds += r
	}
	fmt.Printf("Logical Rounds: %d (Sketch: %d, Forest: %d, MST: %d)\n",
		totalRounds,
		Tracker.RoundsByPhase["Sketch"],
		Tracker.RoundsByPhase["Forest"],
		Tracker.RoundsByPhase["MST"],
	)
}

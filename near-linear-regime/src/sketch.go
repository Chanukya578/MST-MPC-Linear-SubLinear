package main

// Holds computed sketch data for a single vertex
// data is O(log n) repetitions * O(log n) guesses = O(log^2 n) XOR sums
// This structure is sent to the coordinator
type VertexSketch struct {
	XORs [][]uint64
}

// Intializes an empty sketch with dynamic dimensions
func NewVertexSketch(kRepetitions int, kGuesses int) *VertexSketch {
	xorSums := make([][]uint64, kRepetitions)
	for r := 0; r < kRepetitions; r++ {
		xorSums[r] = make([]uint64, kGuesses)
	}
	return &VertexSketch{XORs: xorSums}
}

// ComputeVertexSketch calculates the full sketch for a single vertex.
// This is the function executed by each goroutine in the parallel step.
//
// Input:
// - incidentEdges: The list of all edges connected to this vertex.
// - n: The total number of vertices in the graph (for O(log n) calculations).
// - kRepetitions: Dynamically calculated number of repetitions.
// - kGuesses: Dynamically calculated number of guesses.
//
// Output:
// - *VertexSketch: The computed sketch for this vertex.
func ComputeVertexSketch(incidentEdges []Edge, n int, kRepetitions int, kGuesses int) *VertexSketch {
	sketch := NewVertexSketch(kRepetitions, kGuesses)
	for r := 0; r < kRepetitions; r++ {
		for g := 0; g < kGuesses; g++ {
			k_hat := 1 << g // 2^g
			prob := 1.0 / float64(k_hat)
			xorSum := uint64(0)
			for _, edge := range incidentEdges {
				if isEdgeMarked(edge, r, g, prob) {
					xorSum ^= edge.RandomID
				}
			}
			sketch.XORs[r][g] = xorSum
		}
	}
	return sketch
}


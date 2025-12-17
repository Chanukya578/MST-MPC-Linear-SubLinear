package main

import (
	"math"
	"sync"
)

type sketchResult struct {
	v	Vertex
	sketch	*VertexSketch
}

// ComputeChunkSketches simulates one machine (or set of machines) in Round 1
// receiving a *chunk* of O(n) edges and computing the vertex sketches for
// *only those edges*.
// Input:
// - edges: A slice of edges, assumed to be O(n) in size.
// - vertices: The complete map of all vertices (for initialization).
// - n: The total number of vertices.
// - kRepetitions: Dynamically calculated number of repetitions.
// - kGuesses: Dynamically calculated number of guesses.
// Output:
// - map[Vertex]*VertexSketch: A map from *all* vertices to their
//   sketches computed *only* from the input edges.
func ComputeChunkSketches(edges []Edge, vertices map[Vertex]bool, n int, kRepetitions int, kGuesses int) map[Vertex]*VertexSketch {
	// build adjacency list for this chunk
	adj := make(map[Vertex][]Edge)
	for _, edge := range edges {
		adj[edge.U] = append(adj[edge.U], edge)
		adj[edge.V] = append(adj[edge.V], edge)
	}

	// Parallel Sketch Computation
	// O(1) MPC round, simulated locally with goroutines
	var wg sync.WaitGroup
	sketchChan := make(chan sketchResult, len(vertices))
	for v := range vertices {
		wg.Add(1)
		// launch a goroutine for this vertex
		go func(vertex Vertex, incidentEdges []Edge) {
			defer wg.Done()
			// each goroutine computes its vertex sketch for its chunk
			s := ComputeVertexSketch(incidentEdges, n, kRepetitions, kGuesses)
			sketchChan <- sketchResult{v: vertex, sketch: s}
		}(v, adj[v]) // adj[v] will be "nil" if v has no edges in the current chunk
	}
	wg.Wait()
	close(sketchChan)

	// Aggregate Sketches for this chunk
	chunkSketches := make(map[Vertex]*VertexSketch, len(vertices))
	for res := range sketchChan {
		chunkSketches[res.v] = res.sketch
	}
	return chunkSketches
}

// ComputeForestFromSketches simulates a *single coordinator* machine.
// It receives the *aggregated prefix sketch* (which is O(n log^4 n),
// i.e., ~O(n)) and computes the maximal forest.
//
// This version uses the O(n) vertexReverseIDMap to decode edge IDs
// from the componentXOR, avoiding the need for an O(m) edgeIDMap.
//
// Input:
// - prefixSketch: The aggregated sketch for G'_i = (V, E_0 U ... U E_i).
// - vertices: The map of all vertices.
// - vertexReverseIDMap: An O(n) map from uint32 vertex IDs back to Vertex.
// - kRepetitions: Dynamically calculated number of repetitions.
// - kGuesses: Dynamically calculated number of guesses.
func ComputeForestFromSketches(prefixSketch map[Vertex]*VertexSketch, vertices map[Vertex]bool, vertexReverseIDMap map[uint32]Vertex, kRepetitions int, kGuesses int) *DisjointSet {
	n := len(vertices)
	if n == 0 {
		return NewDisjointSet(vertices)
	}

	dsu := NewDisjointSet(vertices)
	numBoruvkaRounds := int(math.Ceil(math.Log2(float64(n))))

	// log.Printf("[Coordinator] Starting local Boruvka simulation for %d rounds...", numBoruvkaRounds)

	for round := 0; round < numBoruvkaRounds; round++ {
		// 1. Find all current components.
		components := make(map[Vertex][]Vertex)
		for v := range vertices {
			root := dsu.Find(v)
			components[root] = append(components[root], v)
		}

		if len(components) <= 1 {
			// log.Println("[Coordinator] Converged early.")
			break
		}

		// 2. For each component, find an outgoing edge.
		edgesToMerge := make(map[Vertex]Edge) // map[componentRoot]Edge

		for root, componentVertices := range components {
			foundEdge := false
			for r := 0; r < kRepetitions && !foundEdge; r++ {
				for g := 0; g < kGuesses && !foundEdge; g++ {

					// Calculate XOR_A for this (r, g)
					componentXOR := uint64(0)
					for _, v := range componentVertices {
						// Use the aggregated *prefix sketch*
						componentXOR ^= prefixSketch[v].XORs[r][g]
					}

					if componentXOR == 0 {
						continue
					}

					// Decode the edgeID (componentXOR)
					// This componentXOR is a concatenated (uID, vID) edgeID
					idU_uint32 := uint32(componentXOR >> 32)
					idV_uint32 := uint32(componentXOR & 0xFFFFFFFF) // mask to get lower 32 bits

					u, okU := vertexReverseIDMap[idU_uint32]
					v, okV := vertexReverseIDMap[idV_uint32]

					// Check if both vertex IDs are valid and belong to different components
					if okU && okV && dsu.Find(u) != dsu.Find(v) {
						// We found a valid edge crossing the cut
						// Note: The edge weight is not needed for Borůvka's component finding
						edgesToMerge[root] = Edge{U: u, V: v}
						foundEdge = true
						break // Found an edge for this component, move to next r
					}
				}
			}
		}

		// 3. Merge all found edges.
		mergesOccurred := 0
		for _, edge := range edgesToMerge {
			if dsu.Union(edge.U, edge.V) {
				mergesOccurred++
			}
		}

		// log.Printf("[Coordinator] Boruvka Round %d: Found %d components, merged %d edges.", round, len(components), mergesOccurred)
		if mergesOccurred == 0 {
			break
		}
	}

	// log.Println("[Coordinator] Local Borůvka simulation complete.")
	return dsu
}
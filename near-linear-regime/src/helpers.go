package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

// CalculateSketchParams dynamically computes kRepetitions and kGuesses based on n.
func CalculateSketchParams(n int) (int, int) {
	if n <= 1 {
		// Handle small/empty graphs with sensible defaults
		return 2, 2
	}

	logVal := math.Log2(float64(n))
	if logVal < 1.0 {
		logVal = 1.0 // Ensure at least 1
	}

	kGuesses := int(math.Ceil(logVal)) + 1
	kRepetitions := int(math.Ceil(logVal * 2))

	return 2 * kRepetitions, 2 * kGuesses
}

// DisjointSet implements the DSU (Disjoint Set Uion) data structure
// this is used by the coordinator to locally compute the forest
type DisjointSet struct {
	parent map[Vertex]Vertex
}

// NewDisjointSet creates a new DSU structure, initilizing all vertices as their own parents
func NewDisjointSet(vertices map[Vertex]bool) *DisjointSet {
	parent := make(map[Vertex]Vertex, len(vertices))
	for v := range vertices {
		parent[v] = v
	}
	return &DisjointSet{parent: parent}
}

// Returns the representative (root) of the set containing v
// uses path compression
func (d *DisjointSet) Find(v Vertex) Vertex {
	// handle case: vertex might not have been in the initial set
	// can happen if a vertex only appears in later chunks
	if _, ok := d.parent[v]; !ok {
		d.parent[v] = v
		return v
	}
	if d.parent[v] == v {
		return v
	}
	d.parent[v] = d.Find(d.parent[v]) // using path compression
	return d.parent[v]
}

// Merge the sets containing u and v
// returns true if a merge occurred, else false if they were already in the same set
func (d *DisjointSet) Union(u, v Vertex) bool {
	rootU := d.Find(u)
	rootV := d.Find(v)
	if rootU != rootV {
		d.parent[rootU] = rootV // simple union (no ranking)
		return true
	}
	return false
}

// Creates a deep copy of the DisjointSet structure
// Essential for the parallel MST step, as each goroutine needs its own DSU to modify
func (d *DisjointSet) Clone() *DisjointSet {
	newParent := make(map[Vertex]Vertex, len(d.parent))
	for k, v := range d.parent {
		newParent[k] = v
	}
	return &DisjointSet{parent: newParent}
}

// ensures consistent order for hashing (id(u) < id(v) in slides)
func canonicalEdgeID(u, v Vertex) (Vertex, Vertex) {
	if u < v {
		return u, v
	}
	return v, u
}

// isEdgeMarked implements the consistent sampling logic.
// Both endpoints of an edge must make the same decision without communicating.
// We use a hash of the edge's canonical ID, repetition, and guess.
//
// Input:
// - edge: the edge in question
// - r: the current repetition index (0 to kRepetitions-1)
// - g: the current guess index (0 to kGuesses-1)
// - prob: the sampling probability (1.0 / k_hat)
//
// Output:
// - bool: true if the edge is "marked" (sampled)
func isEdgeMarked(edge Edge, r int, g int, prob float64) bool {
	// create a stable and consistent input for the hash
	u, v := canonicalEdgeID(edge.U, edge.V)
	h := sha256.New()

	// convert int vertices into []byte for hashing
	uBytes := make([]byte, 8) // assuming int is atmost 64-bit
	binary.LittleEndian.PutUint64(uBytes, uint64(u))
	h.Write(uBytes)

	vBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(vBytes, uint64(v))
	h.Write(vBytes)

	// also hash the repetitions and guess indexes
	rBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(rBytes, uint32(r))
	h.Write(rBytes)
	
	gBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(gBytes, uint32(g))
	h.Write(gBytes)

	// get a 64-bit hash value from the first 8 bytes of the SHA256 sum
	hashBytes := h.Sum(nil)
	hashVal := binary.LittleEndian.Uint64(hashBytes[:8])

	// determine the threshold for this probability
	threshold := uint64(float64(math.MaxUint64) * prob)

	// return true if our hash falls below the threshold
	return hashVal < threshold
}

// Combines two vertex sketches (s1 and s2), storing the result in s1
// This is the core of the "linear sketch" property
func XORVertexSketches(s1, s2 *VertexSketch) {
	// Read dimensions dynamically from the sketch
	kRepetitions := len(s1.XORs)
	if kRepetitions == 0 {
		return // Nothing to XOR
	}
	kGuesses := len(s1.XORs[0])

	for r := 0; r < kRepetitions; r++ {
		for g := 0; g < kGuesses; g++ {
			s1.XORs[r][g] ^= s2.XORs[r][g]
		}
	}
}

package main

import (
	"log"
	"math/rand"
	"sort"
	"sync"
)

type prefixForestResult struct {
	prefixIndex int
	forest      *DisjointSet
}

type partitionSketchResult struct {
	partitionID int
	sketch      map[Vertex]*VertexSketch
}

func FindMST(g *Graph) []Edge {
	n := len(g.Vertices)
	if n == 0 {
		log.Println("Empty graph, no MST.")
		return []Edge{}
	}

	InitTracker(n, len(g.Edges))

	kRepetitions, kGuesses := CalculateSketchParams(n)
	log.Printf("Using sketch parameters for n=%d: kRepetitions=%d, kGuesses=%d", n, kRepetitions, kGuesses)

	log.Println("Step 1: Sorting edges by weight")
	sort.Slice(g.Edges, func(i, j int) bool {
		return g.Edges[i].Weight < g.Edges[j].Weight
	})

	log.Println("Assigning vertex-based random IDs to all edges...")
	
	// Create a unique O(log n)-bit ID for each vertex
	vertexIDMap := make(map[Vertex]uint32, len(g.Vertices))
	usedVertexIDs := make(map[uint32]bool, len(g.Vertices))
	for v := range g.Vertices {
		var id uint32
		for {
			id = rand.Uint32()
			if id != 0 && !usedVertexIDs[id] {
				usedVertexIDs[id] = true
				vertexIDMap[v] = id
				break
			}
		}
	}

	// Create the reverse map (O(n) size) for coordinators to decode IDs
	vertexReverseIDMap := make(map[uint32]Vertex, len(vertexIDMap))
	for v, id := range vertexIDMap {
		vertexReverseIDMap[id] = v
	}

	// Assign canonical, concatenated IDs to all edges
	for i := range g.Edges {
		idU, okU := vertexIDMap[g.Edges[i].U]
		idV, okV := vertexIDMap[g.Edges[i].V]
		if !okU || !okV {
			log.Fatalf("Error: Vertex not found in map")
		}

		var edgeID uint64
		if idU < idV {
			edgeID = (uint64(idU) << 32) | uint64(idV)
		} else {
			edgeID = (uint64(idV) << 32) | uint64(idU)
		}
		g.Edges[i].RandomID = edgeID
	}

	// #2: Setup Machines and Partitions
	Tracker.StartPhase("Partitioning")
	chunkSize := n
	if chunkSize == 0 {
		chunkSize = 1
	}
	numChunks := (len(g.Edges) + chunkSize - 1) / chunkSize
	numMachines := numChunks // One machine per chunk logic
	log.Printf("Defining %d chunks/machines (n = %d, m = %d, chunksize = %d) ...", numChunks, n, len(g.Edges), chunkSize)

	vertexToMachine := make(map[Vertex]int, n)
	// machineVertices stores the set of vertices assigned to each machine
	machineVertices := make([]map[Vertex]bool, numMachines)
	for i := 0; i < numMachines; i++ {
		machineVertices[i] = make(map[Vertex]bool)
	}

	// Simple Round-Robin assignment
	vList := make([]Vertex, 0, n)
	for v := range g.Vertices {
		vList = append(vList, v)
	}
	// Sort to ensure deterministic assignment for debugging
	sort.Slice(vList, func(i, j int) bool { return vList[i] < vList[j] })

	for i, v := range vList {
		mid := i % numMachines
		vertexToMachine[v] = mid
		machineVertices[mid][v] = true
	}

	// Distribute "Incident Edges"
	machineIncidentIndices := make([][]int, numMachines)
	for i := range g.Edges {
		u := g.Edges[i].U
		v := g.Edges[i].V
		
		mU := vertexToMachine[u]
		mV := vertexToMachine[v]

		machineIncidentIndices[mU] = append(machineIncidentIndices[mU], i)
		if mU != mV {
			machineIncidentIndices[mV] = append(machineIncidentIndices[mV], i)
		}
	}
	Tracker.EndPhase("Partitioning")

	// --- Helper for simulated communication ---
	getGlobalPrefixSketch := func(prefixEdgeLimit int) map[Vertex]*VertexSketch {
		// Start Timer for Sketching
		Tracker.StartPhase("Sketching")
		
		// Log Round: Machines -> Coordinator communication
		Tracker.IncrementPhaseRounds("Sketch", 1)

		var wgSketch sync.WaitGroup
		partChan := make(chan *partitionSketchResult, numMachines)

		for m := 0; m < numMachines; m++ {
			wgSketch.Add(1)
			go func(machineID int) {
				defer wgSketch.Done()

				var relevantEdges []Edge
				for _, edgeIdx := range machineIncidentIndices[machineID] {
					if edgeIdx < prefixEdgeLimit {
						relevantEdges = append(relevantEdges, g.Edges[edgeIdx])
					}
				}

				subsetSketch := ComputeChunkSketches(relevantEdges, machineVertices[machineID], n, kRepetitions, kGuesses)
				
				// ANALYSIS: Estimate size of message sent from Machine -> Coordinator
				msgSize := EstimateSketchMapSize(subsetSketch)
				Tracker.AddBytes("Sketch", msgSize)

				partChan <- &partitionSketchResult{
					partitionID: machineID,
					sketch:      subsetSketch,
				}
			}(m)
		}

		wgSketch.Wait()
		close(partChan)
		
		Tracker.EndPhase("Sketching")

		// Aggregate logic (part of the coordinator's job)
		globalSketch := make(map[Vertex]*VertexSketch, n)
		for res := range partChan {
			for v, s := range res.sketch {
				globalSketch[v] = s
			}
		}
		return globalSketch
	}

	// MPC Round-2: Compute prefix forests
	log.Println("MPC Round-2: Computing all prefix forests in parallel ...")
	
	// Log Round: Coordinator broadcasts tasks (or initial setup)
	Tracker.IncrementPhaseRounds("Forest", 1) 

	var wgPrefix sync.WaitGroup
	prefixChan := make(chan *prefixForestResult, numChunks)
	prefixForests := make(map[int]*DisjointSet, numChunks)

	for i := 0; i < numChunks; i++ {
		wgPrefix.Add(1)
		go func(chunkIdx int) {
			defer wgPrefix.Done()

			// The coordinator computes F'_{chunkIdx - 1}
			prefixIndex := chunkIdx - 1
			var forest *DisjointSet

			if prefixIndex < 0 {
				forest = NewDisjointSet(g.Vertices)
			} else {
				prefixEdgeLimit := (prefixIndex + 1) * chunkSize
				if prefixEdgeLimit > len(g.Edges) {
					prefixEdgeLimit = len(g.Edges)
				}

				log.Printf("	[Coordinator %d] Requesting sketch for prefix < %d edges", chunkIdx, prefixEdgeLimit)
				
				// Distributed Fetch: Get S(E_0 U ... U E_{prefixIndex})
				// This call increments "Sketch" rounds
				prefixSketch := getGlobalPrefixSketch(prefixEdgeLimit)
				
				log.Printf("	[Coordinator %d] Computing forest F'_{%d}", chunkIdx, prefixIndex)
				
				Tracker.StartPhase("ForestComputation")
				forest = ComputeForestFromSketches(prefixSketch, g.Vertices, vertexReverseIDMap, kRepetitions, kGuesses)
				Tracker.EndPhase("ForestComputation")
			}
			
			// ANALYSIS: Estimate size of message (Forest) sent from Coordinator -> Machine
			msgSize := EstimateForestSize(forest)
			Tracker.AddBytes("Forest", msgSize)

			prefixChan <- &prefixForestResult{
				prefixIndex: chunkIdx,
				forest:      forest,
			}
		}(i)
	}

	wgPrefix.Wait()
	close(prefixChan)

	for res := range prefixChan {
		prefixForests[res.prefixIndex] = res.forest
	}
	log.Println("MPC Round-2: All prefix forests computed.")

	// MPC Round-3: Identify MST Edges in Parallel
	Tracker.StartPhase("MSTFinding")
	log.Println("MPC Round-3: Finding MST edges in Parallel ...")
	
	// Log Round: Coordinator -> Machines (start filter)
	Tracker.IncrementPhaseRounds("MST", 1)

	var wgMST sync.WaitGroup
	mstEdgesChan := make(chan []Edge, numChunks)

	for i := 0; i < numChunks; i++ {
		wgMST.Add(1)
		go func(chunkIdx int) {
			defer wgMST.Done()

			// get this chunk's edges (E_i)
			startEdgeIndex := chunkIdx * chunkSize
			endEdgeIndex := (chunkIdx + 1) * chunkSize
			if endEdgeIndex > len(g.Edges) {
				endEdgeIndex = len(g.Edges)
			}
			if startEdgeIndex >= endEdgeIndex {
				mstEdgesChan <- []Edge{}
				return
			}
			edgeChunk := g.Edges[startEdgeIndex:endEdgeIndex]

			// get the corresponding prefix forest F'_{i - 1}
			prefixForest := prefixForests[chunkIdx]

			// run local Kruskal's algo
			localDSU := prefixForest.Clone()
			localMSTEdges := []Edge{}

			for _, edge := range edgeChunk {
				if localDSU.Union(edge.U, edge.V) {
					localMSTEdges = append(localMSTEdges, edge)
				}
			}

			// ANALYSIS: Estimate size of MST edges sent Machine -> Aggregator
			msgSize := EstimateEdgesSize(localMSTEdges)
			Tracker.AddBytes("MSTEdges", msgSize)

			mstEdgesChan <- localMSTEdges
		}(i)
	}

	wgMST.Wait()
	close(mstEdgesChan)
	Tracker.EndPhase("MSTFinding")

	// Aggregate Final MST
	log.Println("Final Step: Aggregating final MST...")
	finalMST := []Edge{}
	for edges := range mstEdgesChan {
		finalMST = append(finalMST, edges...)
	}
	return finalMST
}
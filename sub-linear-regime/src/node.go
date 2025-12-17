package main

import (
	"log"
	"mst/sublinear/comms"
	"mst/sublinear/utils"
	"slices"
	"sync"
)

type Node struct {
	ID    int32
	Phase int32

	Parent   *Node
	Children []*Node

	RequestChan chan *comms.Request // channel to receive requests from children

	Edges     []*utils.Edge
	Fragments map[int32]int32

	OutFile string
}

func NewNode(id int32, outFile string) *Node {
	return &Node{
		ID:          id,
		Phase:       0,
		Children:    []*Node{},
		RequestChan: make(chan *comms.Request, 100),
		Edges:       []*utils.Edge{},
		Fragments:   make(map[int32]int32),
		OutFile:     outFile,
	}
}

func (n *Node) AddChild(child *Node) {
	n.Children = append(n.Children, child)
	child.Parent = n
}

func (n *Node) AddEdges(edges []*utils.Edge) {
	n.Edges = append(n.Edges, edges...)
}

func (n *Node) UpdateFragment(vertex, id int32) {
	n.Fragments[vertex] = id
}

func (n *Node) Run(wg *sync.WaitGroup) {
	defer wg.Done()
	if len(n.Children) == 0 {
		n.leafLoop()
	} else {
		n.nonLeafLoop()
	}
}

// Helper to estimate message sizes for analysis
func estimateRequestSize(req *comms.Request) int64 {
	// Edge: 3 * 4 bytes = 12 bytes
	// Fragment entry: 2 * 4 bytes = 8 bytes
	// Base overhead: ~32 bytes
	size := int64(32)
	size += int64(len(req.Edges) * 12)
	size += int64(len(req.FragmentIds) * 8)
	return size
}

func estimateUpdateSize(up *comms.Update) int64 {
	// Map entry: 2 * 4 bytes = 8 bytes
	size := int64(16) // overhead
	if up != nil {
		size += int64(len(up.Updates) * 8)
	}
	return size
}

// leafLoop handles the logic for leaf nodes (generation of MOEs).
func (n *Node) leafLoop() {
	for {
		// Update Tracker for rounds
		if Tracker != nil {
			Tracker.UpdateMaxRound(n.Phase)
		}

		// Calculate Edges to send
		rawMoes, edges, fragments := n.getEdgesToSend()
		
		noMoreUpdates := len(rawMoes) == 0

		if n.Parent == nil {
			log.Fatalf("Leaf node %d has no parent!", n.ID)
		}

		replyChan := make(chan *comms.Update, 1)
		req := &comms.Request{
			SrcID:         n.ID,
			NoMoreUpdates: noMoreUpdates,
			Edges:         edges,
			FragmentIds:   fragments,
			ReplyChan:     replyChan,
		}

		// ANALYSIS: Track Upward Bytes
		if Tracker != nil {
			Tracker.AddBytes("Upward", estimateRequestSize(req))
		}

		// Send request
		n.Parent.RequestChan <- req

		// Wait for Update
		update := <-replyChan

		// ANALYSIS: Track Downward Bytes
		if Tracker != nil {
			Tracker.AddBytes("Downward", estimateUpdateSize(update))
		}

		// Update State
		n.applyUpdate(update)

		n.Phase++

		if noMoreUpdates {
			break
		}
	}
}

// nonLeafLoop handles the logic for intermediate and root nodes (aggregation).
func (n *Node) nonLeafLoop() {
	for len(n.Children) > 0 {
		if Tracker != nil {
			Tracker.UpdateMaxRound(n.Phase)
		}

		// Wait for requests from ALL children
		requests := make([]*comms.Request, 0, len(n.Children))
		childrenProcessed := 0
		targetChildren := len(n.Children)

		for childrenProcessed < targetChildren {
			req := <-n.RequestChan
			requests = append(requests, req)
			childrenProcessed++
		}

		// Process received data
		n.aggregateData(requests)

		activeChildrenCount := 0
		for _, req := range requests {
			if !req.NoMoreUpdates {
				activeChildrenCount++
			}
		}

		// Upward Propagation (or Root Calculation)
		var update *comms.Update
		if n.Parent != nil {
			// Intermediate Node: Send up to parent
			_, edges, fragments := n.getEdgesToSend()
			noMoreUpdates := (activeChildrenCount == 0)

			replyChan := make(chan *comms.Update, 1)
			req := &comms.Request{
				SrcID:         n.ID,
				NoMoreUpdates: noMoreUpdates,
				Edges:         edges,
				FragmentIds:   fragments,
				ReplyChan:     replyChan,
			}

			// ANALYSIS: Track Upward Bytes
			if Tracker != nil {
				Tracker.AddBytes("Upward", estimateRequestSize(req))
			}

			n.Parent.RequestChan <- req

			// Wait for parent response
			update = <-replyChan

			// ANALYSIS: Track Downward Bytes (received from parent)
			if Tracker != nil {
				Tracker.AddBytes("Downward", estimateUpdateSize(update))
			}

		} else {
			// Root Node: Calculate MOEs locally
			update = n.calculateRootUpdate()
		}

		// Downward Propagation (Send replies to children)
		for _, req := range requests {
			// ANALYSIS: Track Downward Bytes (sending to children)
			if Tracker != nil {
				Tracker.AddBytes("Downward", estimateUpdateSize(update))
			}
			req.ReplyChan <- update
		}

		// Cleanup and Prep for next round
		newChildren := []*Node{}
		doneChildren := make(map[int32]bool)
		for _, req := range requests {
			if req.NoMoreUpdates {
				doneChildren[req.SrcID] = true
			}
		}

		for _, child := range n.Children {
			if !doneChildren[child.ID] {
				newChildren = append(newChildren, child)
			}
		}
		n.Children = newChildren

		n.Edges = []*utils.Edge{}
		n.Phase++
	}
}

// --- Helper Functions ---

func (n *Node) getEdgesToSend() ([]*utils.Edge, []*utils.Edge, map[int32]int32) {
	adjacencyList := utils.CreateAdjacencyList(n.Edges)
	moes := utils.GetMoEs(adjacencyList, n.Fragments)

	filteredMoes := make([]*utils.Edge, 0)
	sr := NewSharedRandomness()
	round := int(n.Phase)

	for _, edge := range moes {
		uFrag := n.Fragments[edge.U]
		vFrag := n.Fragments[edge.V]

		uCol := sr.GetFragmentColour(round, int(uFrag))
		vCol := sr.GetFragmentColour(round, int(vFrag))

		if uCol == vCol {
			// continue 
		}
		filteredMoes = append(filteredMoes, edge)
	}

	fragments := make(map[int32]int32)
	for _, edge := range filteredMoes {
		for _, vertex := range []int32{edge.U, edge.V} {
			fragments[vertex] = n.Fragments[vertex]
		}
	}

	return moes, filteredMoes, fragments
}

func (n *Node) aggregateData(requests []*comms.Request) {
	for _, req := range requests {
		for _, edge := range req.Edges {
			n.Edges = append(n.Edges, utils.NewEdge(edge.U, edge.V, edge.Weight))
		}
		for node, fragment := range req.FragmentIds {
			n.Fragments[node] = fragment
		}
	}
}

func (n *Node) calculateRootUpdate() *comms.Update {
	adjacencyList := utils.CreateAdjacencyList(n.Edges)
	moes := utils.GetMoEs(adjacencyList, n.Fragments)

	updatesMap := make(map[int32]int32)

	for _, edge := range moes {
		srcFragment := int32(n.Fragments[edge.U])
		trgFragment := int32(n.Fragments[edge.V])

		newFrags := func() bool {
			for src, trg := range updatesMap {
				nodes := []int32{srcFragment, trgFragment}
				if slices.Contains(nodes, src) || slices.Contains(nodes, trg) {
					return false
				}
			}
			return true
		}()
		if !newFrags {
			continue
		}

		updatesMap[srcFragment] = trgFragment
		utils.WriteGraph(n.OutFile, []*utils.Edge{edge})
	}

	return &comms.Update{Updates: updatesMap}
}

func (n *Node) applyUpdate(update *comms.Update) {
	if update == nil || update.Updates == nil {
		return
	}
	for srcFrag, trgFrag := range update.Updates {
		for node, frag := range n.Fragments {
			if frag != srcFrag {
				continue
			}
			n.Fragments[node] = trgFrag
		}
	}
}
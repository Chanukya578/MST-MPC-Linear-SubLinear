package main

import (
	"fmt"
	"log"
	"math"
	"mst/sublinear/utils"
	"os"
	"strconv"
	"sync"
)

type GraphMetaData struct {
	vertices int32
	edges    int32
	alpha    float64
}

func NewMetaData(edges []*utils.Edge, alpha float64) *GraphMetaData {
	numVertices, numEdges, _ := utils.GetStats(edges)
	return &GraphMetaData{
		vertices: int32(numVertices),
		edges:    int32(numEdges),
		alpha:    alpha,
	}
}

func (md *GraphMetaData) S() float64 {
	return math.Pow(float64(md.vertices), md.alpha)
}

func (md *GraphMetaData) NumEdgesPerNode() int32 {
	val := int32(math.Floor(md.S()))
	if val < 1 {
		return 1
	}
	return val
}

func createTree(edges []*utils.Edge, md *GraphMetaData, outFile string) ([]*Node, error) {
	numNodes := int(math.Ceil(float64(len(edges)) / float64(md.NumEdgesPerNode())))
	nodeEdgesList, err := utils.Partition(edges, numNodes)
	if err != nil {
		return nil, fmt.Errorf("failed to partition edges: %v", err)
	}

	var nodes []*Node
	idCounter := int32(0)

	// 1. Create Leaf Nodes
	for _, nodeEdges := range nodeEdgesList {
		node := NewNode(idCounter, outFile)
		idCounter++
		
		node.AddEdges(nodeEdges)
		for _, edge := range nodeEdges {
			for _, vertex := range []int32{edge.U, edge.V} {
				node.UpdateFragment(vertex, vertex)
			}
		}
		nodes = append(nodes, node)
	}

	// 2. Build Tree Structure (Bottom-Up)
	NUM_CHILDREN := 2
	activeNodes := make([]*Node, len(nodes))
	copy(activeNodes, nodes)

	for len(activeNodes) > 1 {
		var nextLevel []*Node
		for i := 0; i < len(activeNodes); i += NUM_CHILDREN {
			end := min(i+NUM_CHILDREN, len(activeNodes))
			children := activeNodes[i:end]
			
			parent := NewNode(idCounter, outFile)
			idCounter++

			for _, child := range children {
				parent.AddChild(child)
			}

			nodes = append(nodes, parent)
			nextLevel = append(nextLevel, parent)
		}
		activeNodes = nextLevel
	}

	return nodes, nil
}

func calcMST(graphFile string, outFile string, alpha float64) error {
	edges, err := utils.ReadGraph(graphFile)
	if err != nil {
		return err
	}
	
	// Initialize Analysis Tracker
	md := NewMetaData(edges, alpha)
	InitTracker(md.vertices, md.edges, alpha)

	nodes, err := createTree(edges, md, outFile)
	if err != nil {
		return fmt.Errorf("failed to create tree: %v", err)
	}

	log.Printf("Starting Simulation: V=%d, E=%d, Alpha=%.2f, Nodes=%d", md.vertices, md.edges, alpha, len(nodes))

	var wg sync.WaitGroup
	for _, node := range nodes {
		wg.Add(1)
		go node.Run(&wg)
	}

	wg.Wait()
	return nil
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("usage: go run *.go <infile> <outfile> <alpha> [results_csv]")
		os.Exit(1)
	}

	infile := os.Args[1]
	outfile := os.Args[2]
	alpha, err := strconv.ParseFloat(os.Args[3], 64)
	if err != nil {
		log.Fatalf("[ERROR] failed to parse alpha: %v", err)
	}
	
	resultsCsv := "results.csv"
	if len(os.Args) >= 5 {
		resultsCsv = os.Args[4]
	}

	os.Remove(outfile)

	err = calcMST(infile, outfile, alpha)
	if err != nil {
		log.Fatalf("[ERROR] failed to run: %v", err)
	}

	// Post-processing for stats
	mstEdges, _ := utils.ReadGraph(outfile)
	_, _, weight := utils.GetStats(mstEdges)
	
	// We save partial results here; the shell script will fill in expected weight and diff
	// passing '0' for expected and diff for now
	if Tracker != nil {
		Tracker.SaveResults(resultsCsv, weight, 0, 0.0, 0)
		log.Printf("Results saved to %s", resultsCsv)
	}
}
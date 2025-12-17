package main

import (
	"bufio"
	"fmt"
	"os"
)

type Vertex int // assuming the vertices are of type "int"

type Edge struct {
	U	Vertex
	V	Vertex
	Weight float64
	RandomID	uint64 // for graph sketching (taking XORs)
}

type Graph struct {
	Vertices map[Vertex]bool
	Edges []Edge
}

func NewGraph() *Graph {
	return &Graph{
		Vertices: make(map[Vertex]bool),
		Edges: []Edge{},
	}
}

func (g *Graph) AddEdge(u, v Vertex, weight float64) {
	g.Edges = append(g.Edges, Edge{U: u, V: v, Weight: weight})
	g.Vertices[u] = true
	g.Vertices[v] = true
}

func LoadGraphFromFile(filepath string) (*Graph, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("could not open file %s: %w", filepath, err)
	}
	defer file.Close()

	g := NewGraph()
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return nil, fmt.Errorf("file is empty")
	}
	header := scanner.Text() // 1000 5000
	var numVertices, numEdges int
	_, err = fmt.Sscanf(header, "%d %d", &numVertices, &numEdges)
	if err != nil {
		return nil, fmt.Errorf("could not parse header line '%s': %w", header, err)
	}
	// initialize vertices map
	// ASSUMPTION: vertices are 1-based indexed
	for i := 1; i <= numVertices; i++ {
		g.Vertices[(Vertex(i))] = true // typecast int into Vertex
	}

	lineNum := 1
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		var u, v int
		var weight float64
		_, err := fmt.Sscanf(line, "%d %d %f", &u, &v, &weight)
		if err != nil {
			continue // skip empty lines (or) lines that don't parse
		}
		g.AddEdge(Vertex(u), Vertex(v), weight)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}
	return g, nil
}
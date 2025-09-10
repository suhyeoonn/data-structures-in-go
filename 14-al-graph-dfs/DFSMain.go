package main

import "fmt"

func main() {
	var graph ALGraph
	GraphInit(&graph, 7)

	AddEdge(&graph, A, D)
	AddEdge(&graph, A, B)
	AddEdge(&graph, B, C)
	AddEdge(&graph, D, C)
	AddEdge(&graph, D, E)
	AddEdge(&graph, E, F)
	AddEdge(&graph, E, G)

	ShowGraphEdgeInfo(&graph)

	DFSShowGraphVertex(&graph, A)
	fmt.Println()
	DFSShowGraphVertex(&graph, C)
	fmt.Println()
	DFSShowGraphVertex(&graph, E)
	fmt.Println()
	DFSShowGraphVertex(&graph, G)
	fmt.Println()
}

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

	BFSShowGraphVertex(&graph, A)
	fmt.Println()
	BFSShowGraphVertex(&graph, C)
	fmt.Println()
	BFSShowGraphVertex(&graph, E)
	fmt.Println()
	BFSShowGraphVertex(&graph, G)
	fmt.Println()
}

package main

import "fmt"

const (
	A = iota
	B
	C
	D
	E
	F
	G
	H
	I
	J
)

type ALGraph struct {
	numV    int
	numE    int
	adjList []*List
}

func GraphInit(pg *ALGraph, nv int) {
	pg.numV = nv

	pg.adjList = make([]*List, nv)

	for i := 0; i < nv; i++ {
		pg.adjList[i] = ListInit()
		pg.adjList[i].SetSortRule(WhoIsPrecede)
	}
}

func GraphDestroy(pg *ALGraph) {
	pg.adjList = nil
	pg.numE = 0
	pg.numV = 0
}

func AddEdge(pg *ALGraph, fromV, toV int) {
	pg.adjList[fromV].LInsert(LData(toV))
	pg.adjList[toV].LInsert(LData(fromV))
	pg.numE++
}

func ShowGraphEdgeInfo(pg *ALGraph) {
	var vx LData
	for i := 0; i < pg.numV; i++ {
		fmt.Printf("%c와 연결된 정점: ", i+65)

		if pg.adjList[i].LFirst(&vx) {
			fmt.Printf("%c ", vx+65)
			for pg.adjList[i].LNext(&vx) {
				fmt.Printf("%c ", vx+65)
			}
		}
		fmt.Println()
	}
}

func WhoIsPrecede(data1, data2 LData) int {
	if data1 < data2 {
		return 0
	} else {
		return 1
	}
}

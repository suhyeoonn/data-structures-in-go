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
	numV      int     // 정점의 수
	numE      int     // 간선의 수
	adjList   []*List // 간선의 정보
	visitInfo []int   // 방문한 정점의 정보
}

func GraphInit(pg *ALGraph, nv int) {
	pg.numV = nv

	pg.adjList = make([]*List, nv)

	for i := 0; i < nv; i++ {
		pg.adjList[i] = ListInit()
		pg.adjList[i].SetSortRule(WhoIsPrecede)
	}

	pg.visitInfo = make([]int, pg.numV)
}

func GraphDestroy(pg *ALGraph) {
	pg.adjList = nil
	pg.numE = 0
	pg.numV = 0
	pg.visitInfo = nil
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

func BFSShowGraphVertex(pg *ALGraph, startV int) {
	visitV := startV
	var nextV LData

	queue := QueueInit()
	VisitVertex(pg, visitV) // 시작 정점 방문

	for pg.adjList[visitV].LFirst(&nextV) {
		// f := false
		if VisitVertex(pg, int(nextV)) {
			queue.Enqueue(int(nextV))
		}

		for pg.adjList[visitV].LNext(&nextV) {
			if VisitVertex(pg, int(nextV)) {
				queue.Enqueue(int(nextV))
			}
		}

		if queue.IsEmpty() {
			break
		}

		visitV = queue.Dequeue()
	}

	// 이후의 탐색을 위해서 탐색 정보 초기화
	pg.visitInfo = make([]int, pg.numV)
}

// 두 번째 매개변수로 전달된 이름의 정점에 방문
func VisitVertex(pg *ALGraph, visitV int) bool {
	if pg.visitInfo[visitV] == 0 {
		pg.visitInfo[visitV] = 1
		fmt.Printf("%c ", visitV+65)
		return true
	}
	return false
}

func WhoIsPrecede(data1, data2 LData) int {
	if data1 < data2 {
		return 0
	} else {
		return 1
	}
}

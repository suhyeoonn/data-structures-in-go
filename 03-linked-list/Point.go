package main

import "fmt"

// 구조체 변수의 주소 값 저장하기
type Point struct {
	xpos int
	ypos int
}

func SetPointPos(ppos *Point, posx int, ypos int) {
	ppos.xpos = posx
	(*ppos).ypos = ypos
}

func ShowPointPos(ppos *Point) {
	fmt.Printf("[%d, %d]", ppos.xpos, ppos.ypos)
}

func PointComp(pos1 *Point, pos2 *Point) int {
	if pos1.xpos == pos2.xpos && pos1.ypos == pos2.ypos {
		return 0
	} else if pos1.xpos == pos2.xpos {
		return 1
	} else if pos1.ypos == pos2.ypos {
		return 2
	}
	return -1
}

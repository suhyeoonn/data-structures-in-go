package main

// import "fmt"

// func PointListMain() {
// 	list := ListInit()
// 	var compPos Point
// 	var ppos LData

// 	ppos = &Point{}
// 	SetPointPos(ppos, 2, 1)
// 	list.LInsert(ppos)

// 	ppos = &Point{}
// 	SetPointPos(ppos, 2, 2)
// 	list.LInsert(ppos)

// 	ppos = &Point{}
// 	SetPointPos(ppos, 3, 1)
// 	list.LInsert(ppos)

// 	ppos = &Point{}
// 	SetPointPos(ppos, 3, 2)
// 	list.LInsert(ppos)

// 	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

// 	if list.LFirst(&ppos) {
// 		ShowPointPos(ppos)

// 		for list.LNext(&ppos) {
// 			ShowPointPos(ppos)
// 		}
// 	}
// 	fmt.Printf("\n")

// 	// xpoos가 2인 데이터 삭제
// 	compPos.xpos = 2
// 	compPos.ypos = 0

// 	if list.LFirst(&ppos) {
// 		if PointComp(ppos, &compPos) == 1 {
// 			list.LRemove()
// 		}

// 		for list.LNext(&ppos) {
// 			if PointComp(ppos, &compPos) == 1 {
// 				list.LRemove()
// 			}
// 		}
// 	}

// 	// 삭제 후 남은 데이터 전체 출력
// 	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

// 	if list.LFirst(&ppos) {
// 		ShowPointPos(ppos)

// 		for list.LNext(&ppos) {
// 			ShowPointPos(ppos)
// 		}
// 	}
// 	fmt.Printf("\n")
// }

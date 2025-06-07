package main

import (
	"fmt"
	"math/rand"
	"time"
)

// 시뮬레이션에서 큐가 어떻게 활용되는지 보이는 예제
/*
* 점심시간은 1시간이고 그 동안 고객은 15초에 1명씩 주문을 하는 것으로 간주
* 한 명의 고객은 하나의 버거만을 주문한다고 가정
* 모든 고객은 무작위로 메뉴를 선택
* 햄버거를 만드는 사람은 1명으로 동시에 둘 이상의 버거가 만들어지지 않는다.
* 주문한 메뉴를 받을 다음 고객은 대기실에서 나와 대기한다.
 */
const CUS_COME_TERM = 15 // 고객의 주문 간격: 초단위

const (
	CHE_BUR = iota // 치즈버거 상수
	BUL_BUR        // 불고기버거
	DUB_BUR        // 더블버거
)

const (
	CHE_TERM = 12 // 치즈버거 제작 시간: 초 단위
	BUL_TERM = 15
	DUB_TERM = 24
)

func main() {
	makeProc := 0 // 햄버거 제작 진행상황
	var cheOrder, bulOrder, dubOrder int

	que := QueueInit()
	rand.Seed(time.Now().UnixNano())

	for sec := 0; sec < 3600; sec++ {
		if sec%CUS_COME_TERM == 0 {
			switch rand.Int() % 3 {
			case CHE_BUR:
				que.Enqueue(CHE_TERM)
				cheOrder++

			case BUL_BUR:
				que.Enqueue(BUL_TERM)
				bulOrder++
			case DUB_BUR:
				que.Enqueue(DUB_TERM)
				dubOrder++
			}
		}

		if makeProc <= 0 && !que.IsEmpty() {
			makeProc = que.Dequeue() // 대기실에서 나와서 대기한다
			fmt.Printf("makeProc: %d\n", makeProc)
		}
		makeProc--
	}

	fmt.Printf("Simulation Report! \n")
	fmt.Printf(" - Cheese burger: %d \n", cheOrder)
	fmt.Printf(" - Bulgogi burger: %d \n", bulOrder)
	fmt.Printf(" - Double burger: %d \n", dubOrder)
	fmt.Printf(" - Waiting room size: %d \n", QUE_LEN)

}

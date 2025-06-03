package main

// import "fmt"

// func ListMain() {
// 	// ArrayList의 생성 및 초기화
// 	var list = ListInit()

// 	// 5개의 데이터 저장
// 	list.LInsert(11)
// 	list.LInsert(11)
// 	list.LInsert(22)
// 	list.LInsert(22)
// 	list.LInsert(33)

// 	// 저장된 데이터의 전체 출력
// 	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

// 	// 첫 번째 데이터 조회
// 	// 처음부터 참조를 새롭게 시작하기 위해서는 데이터의 참조위치 정보를 초기화해야한다.
// 	// 참고: LNext 함수를 호출할 때마다 '다음'에 저장된 데이터를 얻을 수 있다.
// 	var data LData
// 	if list.LFirst(&data) {
// 		fmt.Printf("%d ", data)

// 		// 두 번째 이후의 데이터 조회
// 		for list.LNext(&data) {
// 			fmt.Printf("%d ", data)
// 		}
// 	}
// 	fmt.Printf("\n\n")

// 	// 숫자 22을 탐색하여 모두 삭제
// 	if list.LFirst(&data) {
// 		if(data == 22) {
// 			list.LRemove()
// 		}

// 		for list.LNext(&data) {
// 			if data == 22 {
// 				list.LRemove()
// 			}
// 		}
// 	}

// 	// 삭제 후 남은 데이터 전체 출력
// 	fmt.Printf(" 현재 데이터의 수: %d \n", list.LCount())

// 	if (list.LFirst(&data)) {
// 		fmt.Printf("%d ", data)

// 		for list.LNext(&data) {
// 			fmt.Printf("%d ", data)
// 		}
// 	}
// 	fmt.Printf("\n\n")
// }
//

package main

import "fmt"

// 특성이 정적인 배열은 필요로 하는 메모리의 크기에 유연하게 대처하지 못한다. 그래서 등장한 것이 동적인 메모리의 구성이다
type Node struct {
	data int
	next *Node
}

func LinkedRead() {
	var head *Node = nil
	var tail *Node = nil
	var cur *Node

	var newNode *Node
	var readData int

	for {
		fmt.Printf("자연수 입력: ")
		fmt.Scanf("%d", &readData)
		if readData < 1 {
			break
		}

		// 노드의 추가과정
		newNode = &Node{data: readData, next: nil}

		if head == nil {
			head = newNode
		} else {
			tail.next = newNode
		}

		tail = newNode
	}

	fmt.Printf("\n")

	// 입력 받은 데이터의 출력과정
	fmt.Println("입력 받은 데이터의 전체출력")
	if head == nil {
		fmt.Println("저장된 자연수가 존재하지 않습니다.")
	} else {
		cur = head
		fmt.Printf("%d ", cur.data)

		for cur.next != nil {
			cur = cur.next
			fmt.Printf("%d ", cur.data)
		}
	}
	fmt.Printf("\n\n")

	// 메모리의 해제과정
	if head == nil {
		return // 해제할 노드가 존재하지 않는다
	}

	delNode := head
	delNextNode := head.next

	fmt.Printf("%d를 삭제합니다.\n", head.data)
	delNode = nil // free(delNode)와 유사하게 참조 끊기

	for delNextNode != nil {
		delNode = delNextNode
		delNextNode = delNode.next

		fmt.Printf("%d를 삭제합니다.\n", delNode.data)
		delNode = nil
	}

}

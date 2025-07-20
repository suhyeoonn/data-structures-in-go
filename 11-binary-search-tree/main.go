package main

import "fmt"

func main() {
	// var sNode *BTreeNode

	bstRoot := BSTMakeAndInit()

	BSTInsert(&bstRoot, 5)
	BSTInsert(&bstRoot, 8)
	BSTInsert(&bstRoot, 1)
	BSTInsert(&bstRoot, 6)
	BSTInsert(&bstRoot, 4)
	BSTInsert(&bstRoot, 9)
	BSTInsert(&bstRoot, 3)
	BSTInsert(&bstRoot, 2)
	BSTInsert(&bstRoot, 7)

	BSTShowAll(bstRoot)
	fmt.Println()
	BSTRemove(&bstRoot, 3)
	// sNode = nil

	BSTShowAll(bstRoot)
	fmt.Println()
	BSTRemove(&bstRoot, 8)
	// sNode = nil

	BSTShowAll(bstRoot)
	fmt.Println()
	BSTRemove(&bstRoot, 1)
	// sNode = nil

	BSTShowAll(bstRoot)
	fmt.Println()
	BSTRemove(&bstRoot, 6)
	// sNode = nil

	BSTShowAll(bstRoot)
	fmt.Println()

	// // 1이 저장된 노드 탐색
	// sNode = BSTSearch(bstRoot, 1)
	// if sNode == nil {
	// 	fmt.Printf("탐색 실패 \n")
	// } else {
	// 	fmt.Printf("탐색에 성공한 키의 값: %d \n", BSTGetNodeData((sNode)))
	// }

	// sNode = BSTSearch(bstRoot, 4)
	// if sNode == nil {
	// 	fmt.Printf("탐색 실패 \n")
	// } else {
	// 	fmt.Printf("탐색에 성공한 키의 값: %d \n", BSTGetNodeData((sNode)))
	// }

	// sNode = BSTSearch(bstRoot, 6)
	// if sNode == nil {
	// 	fmt.Printf("탐색 실패 \n")
	// } else {
	// 	fmt.Printf("탐색에 성공한 키의 값: %d \n", BSTGetNodeData((sNode)))
	// }

	// sNode = BSTSearch(bstRoot, 7)
	// if sNode == nil {
	// 	fmt.Printf("탐색 실패 \n")
	// } else {
	// 	fmt.Printf("탐색에 성공한 키의 값: %d \n", BSTGetNodeData((sNode)))
	// }
}

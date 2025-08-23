package main

import "fmt"

func main() {
	var avlRoot *BTreeNode
	var clNode *BTreeNode
	var crNode *BTreeNode

	avlRoot = BSTMakeAndInit()

	// BSTInsert(&avlRoot, 1)
	// BSTInsert(&avlRoot, 2)
	// BSTInsert(&avlRoot, 3)
	// BSTInsert(&avlRoot, 4)
	// BSTInsert(&avlRoot, 5)
	// BSTInsert(&avlRoot, 6)
	// BSTInsert(&avlRoot, 7)
	// BSTInsert(&avlRoot, 8)
	// BSTInsert(&avlRoot, 9)

	// fmt.Printf("루트 노드: %d \n", avlRoot.GetData())

	// clNode = avlRoot.GetLeftSubTree()
	// crNode = avlRoot.GetRightSubTree()
	// fmt.Printf("왼쪽1: %d, 오른쪽1: %d \n", clNode.GetData(), crNode.GetData())

	// clNode = clNode.GetLeftSubTree()
	// crNode = crNode.GetRightSubTree()
	// fmt.Printf("왼쪽2: %d, 오른쪽2: %d \n", clNode.GetData(), crNode.GetData())

	// clNode = clNode.GetLeftSubTree()
	// crNode = crNode.GetRightSubTree()
	// fmt.Printf("왼쪽3: %d, 오른쪽3: %d \n", clNode.GetData(), crNode.GetData())

	// clNode = clNode.GetLeftSubTree()
	// crNode = crNode.GetRightSubTree()
	// fmt.Printf("왼쪽4: %d, 오른쪽4: %d \n", clNode.GetData(), crNode.GetData())

	// BSTInsert(&avlRoot, 5)
	// BSTInsert(&avlRoot, 2)
	// BSTInsert(&avlRoot, 3)

	// fmt.Printf("루트 노드: %d \n", avlRoot.GetData())
	// clNode = avlRoot.GetLeftSubTree()
	// crNode = avlRoot.GetRightSubTree()
	// fmt.Printf("왼쪽1: %d, 오른쪽1: %d \n", clNode.GetData(), crNode.GetData())

	BSTInsert(&avlRoot, 2)
	BSTInsert(&avlRoot, 7)
	BSTInsert(&avlRoot, 4)

	fmt.Printf("루트 노드: %d \n", avlRoot.GetData())
	clNode = avlRoot.GetLeftSubTree()
	crNode = avlRoot.GetRightSubTree()
	fmt.Printf("왼쪽1: %d, 오른쪽1: %d \n", clNode.GetData(), crNode.GetData())
}

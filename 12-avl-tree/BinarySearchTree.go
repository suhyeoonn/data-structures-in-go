package main

import "fmt"

func BSTMakeAndInit() *BTreeNode {
	return nil //MakeBTreeNode()
}

func BSTGetNodeData(node *BTreeNode) int {
	return node.data
}

func BSTInsert(root **BTreeNode, data int) {
	cNode := *root
	var pNode *BTreeNode
	for cNode != nil {
		if data == cNode.data {
			return
		}

		pNode = cNode

		if cNode.data > data {
			cNode = cNode.GetLeftSubTree()
		} else {
			cNode = cNode.GetRightSubTree()
		}
	}

	newNode := &BTreeNode{data: data}

	if *root != nil {
		if data < pNode.data {
			pNode.MakeLeftSubTree(newNode)
		} else {
			pNode.MakeRightSubTree(newNode)
		}
	} else {
		*root = newNode
	}
	Rebalance(root)
}

func BSTSearch(root *BTreeNode, data int) *BTreeNode {

	node := root
	for node != nil {
		if node.data > data {
			node = node.GetLeftSubTree()
		} else if node.data < data {
			node = node.GetRightSubTree()
		} else {
			return node
		}
	}
	return nil
}

func BSTRemove(root **BTreeNode, data int) {
	vRoot := &BTreeNode{}

	// 단말노드 없음
	node := *root
	parent := vRoot
	vRoot.right = *root

	for node != nil {
		if node.data > data {
			parent = node
			node = node.GetLeftSubTree()
		} else if node.data < data {
			parent = node
			node = node.GetRightSubTree()
		} else {
			break
		}
	}
	if node.left == nil && node.right == nil {
		if parent.data > node.data {
			parent.left = nil
		} else {
			parent.right = nil
		}
	} else if node.left == nil || node.right == nil {
		var dcNode *BTreeNode

		if node.left != nil {
			dcNode = node.left
		} else {
			dcNode = node.right
		}

		if parent.GetLeftSubTree() == node {
			parent.left = dcNode
		} else {
			parent.right = dcNode
		}
	} else {
		mNode := node.right // 대체 노드
		mpNode := node      // 대체 노드의 부모

		// 우측 트리에서 가장 작은 값 찾기
		for mNode.left != nil {
			mpNode = mNode
			mNode = mNode.left
		}

		// 대체 노드 값을 삭제할 노드에 대입
		node.data = mNode.data

		// 대체 노드의 부모 노드와 자식 노드 연결
		//mNode는 오른쪽 서브트리에서 가장 작은 값을 가진 후계자 노드입니다.
		//그리고 그 후계자 노드는 왼쪽 자식이 없기 때문에(위에서 왼쪽 트리를 반복적으로 돌면서 제일 작은 값을 찾았기 때문에), 그 위치에 올 수 있는 건 오직 오른쪽 자식뿐입니다.
		if mpNode.left == mNode {
			mpNode.left = mNode.right
		} else {
			mpNode.right = mNode.right
		}

	}

	// 삭제된 노드가 루트 노드인 경우
	if vRoot.right != *root {
		*root = vRoot.right
	}

	Rebalance(root)
}

func BSTShowAll(root *BTreeNode) {
	InorderTraverse(root, func(i int) { fmt.Printf("%d ", i) })
}

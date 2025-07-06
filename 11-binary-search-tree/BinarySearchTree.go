package main

import "fmt"

func BSTMakeAndInit() *BTreeNode {
	return MakeBTreeNode()
}

// 노드에 저장된 데이터 반환
func BSTGetNodeData(bst *BTreeNode) int {
	return bst.data
}

// BST를 대상으로 데이터 저장(노드의 생성과정 포함)
func BSTInsert(pRoot *BTreeNode, data int) {
	node := &BTreeNode{
		data: data,
	}

	tree := pRoot
	for tree != nil {
		if tree.GetData() < data {
			if tree.right == nil {
				tree.right = node
				break
			}
			tree = tree.right
		} else {
			if tree.left == nil {
				tree.left = node
				break
			}
			tree = tree.left
		}
	}

	if pRoot == nil {
		pRoot = node
	}

}

// BST를 대상으로 데이터 탐색
func BSTSearch(bst *BTreeNode, target int) *BTreeNode {
	node := bst

	for node != nil {
		if node.data > target {
			node = node.left
		} else if node.data < target {
			node = node.right
		} else {
			return node
		}
	}

	return nil
}

// 트리에서 노드를 제거하고 제거된 노드의 주소 값을 반환
func BSTRemove(pRoot *BTreeNode, target int) *BTreeNode {
	pVRoot := MakeBTreeNode() // 가상 루트 노드
	pNode := pVRoot           // parent node
	cNode := pRoot            // current node
	var dNode *BTreeNode      // delete node

	// 루트 노드를 pVRoot가 가리키는 노드의 오른쪽 자신 노드가 되게 한다
	ChangeRightSubTree(pVRoot, pRoot)

	// 삭제 대상인 노드를 탐색
	for cNode != nil && cNode.data != target {
		pNode = cNode

		if target < cNode.data {
			cNode = cNode.left
		} else {
			cNode = cNode.right
		}
	}

	if cNode == nil {
		return nil
	}

	dNode = cNode

	// 첫 번째 경우: 삭제 대상이 단말 노드인 경우
	if dNode.left == nil && dNode.right == nil {
		if pNode.left == dNode {
			pNode.RemoveLeftSubTree()
		} else {
			pNode.RemoveRightSubTree()
		}
	} else if dNode.left == nil || dNode.right == nil {
		var dcNode *BTreeNode

		if dNode.left != nil {
			dcNode = dNode.left
		} else {
			dcNode = dNode.right
		}

		if pNode.left == dNode {
			ChangeLeftSubTree(pNode, dcNode)
		} else {
			ChangeRightSubTree(pNode, dcNode)
		}
	} else {
		mNode := dNode.right
		mpNode := dNode

		delData := 0

		// 삭제 대상의 대체 노드를 찾는다
		for mNode != nil {
			mpNode = mNode
			mNode = mNode.left
		}

		// 대체 노드에 저장된 값을 삭제할 노드에 대입
		delData = dNode.data
		dNode.data = mNode.data

		// 대체 노드의 부모 노드와 자식 노드 연결
		if mpNode.left == mNode {
			ChangeLeftSubTree(mpNode, mNode.right)
		} else {
			ChangeRightSubTree(mpNode, mNode.right)
		}

		dNode = mNode
		dNode.data = delData
	}

	// 삭제된 노드가 루트 노드인 경우에 대한 추가적인 처리
	if pVRoot.right != pRoot {
		pRoot = pVRoot.right
	}

	return dNode

}

func ShowIntData(data int) {
	fmt.Printf("%d ", data)
}

// 이진 탐색 트리에 저장된 모든 노드 데이터 출력
func BSTShowAll(bst *BTreeNode) {
	InorderTraverse(bst, ShowIntData)
}

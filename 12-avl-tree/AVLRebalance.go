package main

import "fmt"

// 트리의 높이를 계산하여 반환
func GetHeight(bst *BTreeNode) int {
	var leftH int
	var rightH int

	if bst == nil {
		return 0
	}

	leftH = GetHeight(bst.GetLeftSubTree())
	rightH = GetHeight(bst.GetRightSubTree())

	if leftH > rightH {
		return leftH + 1
	} else {
		return rightH + 1
	}
}

// 두 서브 트리의 '높이의 차(균형 인수)'를 반환
func GetHeightDiff(bst *BTreeNode) int {
	var lsh int
	var rsh int

	if bst == nil {
		return 0
	}

	lsh = GetHeight(bst.GetLeftSubTree())
	rsh = GetHeight(bst.GetRightSubTree())
	return lsh - rsh
}

func RotateLL(bst *BTreeNode) *BTreeNode {
	var pNode *BTreeNode
	var cNode *BTreeNode

	pNode = bst
	cNode = pNode.GetLeftSubTree()

	ChangeLeftSubTree(pNode, cNode.GetRightSubTree())
	ChangeRightSubTree(cNode, pNode)

	return cNode
}

func RotateRR(bst *BTreeNode) *BTreeNode {
	var pNode *BTreeNode
	var cNode *BTreeNode

	pNode = bst
	cNode = pNode.GetRightSubTree()

	ChangeRightSubTree(pNode, cNode.GetLeftSubTree())
	ChangeLeftSubTree(cNode, pNode)

	return cNode
}

func RotateLR(bst *BTreeNode) *BTreeNode {
	var pNode *BTreeNode
	var cNode *BTreeNode

	pNode = bst
	cNode = pNode.GetLeftSubTree()

	ChangeLeftSubTree(pNode, RotateRR(cNode))

	return RotateLL(pNode)
}

func RotateRL(bst *BTreeNode) *BTreeNode {
	var pNode *BTreeNode
	var cNode *BTreeNode

	pNode = bst
	cNode = pNode.GetRightSubTree()

	ChangeRightSubTree(pNode, RotateLL(cNode))

	return RotateRR(pNode)
}

func Rebalance(pRoot **BTreeNode) *BTreeNode {
	hDiff := GetHeightDiff(*pRoot)

	// 균형 인수가 +2 이상이면 LL 또는 LR 상태이다.
	if hDiff > 1 {
		if GetHeightDiff((*pRoot).GetLeftSubTree()) > 0 {
			*pRoot = RotateLL(*pRoot)
		} else {
			*pRoot = RotateLR(*pRoot)
		}
	}

	// 균형 인수가 -2 이하이면 RR 또는 RL 상태이다.
	if hDiff < -1 {
		if GetHeightDiff((*pRoot).GetRightSubTree()) < 0 {
			fmt.Printf("hight diff: %d \n", GetHeightDiff((*pRoot).GetRightSubTree()))
			*pRoot = RotateRR(*pRoot)
		} else {
			*pRoot = RotateRL(*pRoot)
		}

	}
	return *pRoot
}

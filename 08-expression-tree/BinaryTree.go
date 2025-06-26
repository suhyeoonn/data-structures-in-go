package main

type BTreeNode struct {
	data  int
	left  *BTreeNode
	right *BTreeNode
}

func MakeBTreeNode(data int) *BTreeNode {
	return &BTreeNode{
		data: data,
	}
}

func (t *BTreeNode) MakeLeftSubTree(tree *BTreeNode) {
	t.left = tree
}

func (t *BTreeNode) MakeRightSubTree(tree *BTreeNode) {
	t.right = tree
}

func InorderTraverse(bt *BTreeNode, action func(int)) {

	if bt == nil {
		return
	}

	InorderTraverse(bt.left, action)
	action(bt.data)
	InorderTraverse(bt.right, action)
}

func PreorderTraverse(bt *BTreeNode, action func(int)) {

	if bt == nil {
		return
	}

	action(bt.data)
	PreorderTraverse(bt.left, action)
	PreorderTraverse(bt.right, action)
}

func PostorderTraverse(bt *BTreeNode, action func(int)) {

	if bt == nil {
		return
	}

	PostorderTraverse(bt.left, action)
	PostorderTraverse(bt.right, action)
	action(bt.data)
}

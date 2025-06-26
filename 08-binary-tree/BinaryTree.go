package main

type BTreeNode struct {
	data  int
	left  *BTreeNode
	right *BTreeNode
}

func MakeBTreeNode() *BTreeNode {
	return &BTreeNode{}
}

func (bt *BTreeNode) SetData(data int) {
	bt.data = data
}

func (bt *BTreeNode) MakeLeftSubTree(tree *BTreeNode) {
	bt.left = tree
}

func (bt *BTreeNode) MakeRightSubTree(tree *BTreeNode) {
	bt.right = tree
}

func GetData(tree *BTreeNode) int {
	return tree.data
}

func GetLeftSubTree(tree *BTreeNode) *BTreeNode {
	return tree.left
}

func GetRightSubTree(tree *BTreeNode) *BTreeNode {
	return tree.right
}

func DeleteTree(tree **BTreeNode) {
	if *tree == nil {
		return
	}

	DeleteTree(&(*tree).left)
	DeleteTree(&(*tree).right)
	*tree = nil
}

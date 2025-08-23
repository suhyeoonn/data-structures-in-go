package main

type BTreeNode struct {
	data  int
	left  *BTreeNode
	right *BTreeNode
}

func MakeBTreeNode() *BTreeNode {
	return &BTreeNode{}
}

func (bt *BTreeNode) GetData() int {
	return bt.data
}

func (bt *BTreeNode) SetData(data int) {
	bt.data = data
}

func (bt *BTreeNode) GetLeftSubTree() *BTreeNode {
	return bt.left
}

func (bt *BTreeNode) GetRightSubTree() *BTreeNode {
	return bt.right
}

func (bt *BTreeNode) MakeLeftSubTree(subNode *BTreeNode) {
	bt.left = subNode
}

func (bt *BTreeNode) MakeRightSubTree(subNode *BTreeNode) {
	bt.right = subNode
}

func (bt *BTreeNode) RemoveLeftSubTree() *BTreeNode {
	delNode := bt.left
	bt.left = nil
	return delNode
}

func (bt *BTreeNode) RemoveRightSubTree() *BTreeNode {
	delNode := bt.right
	bt.right = nil
	return delNode
}

func ChangeLeftSubTree(main, sub *BTreeNode) {
	main.left = sub
}

func ChangeRightSubTree(main, sub *BTreeNode) {
	main.right = sub
}

func InorderTraverse(bt *BTreeNode, action func(int)) {

	if bt == nil {
		return
	}

	InorderTraverse(bt.left, action)
	action(bt.data)
	InorderTraverse(bt.right, action)
}

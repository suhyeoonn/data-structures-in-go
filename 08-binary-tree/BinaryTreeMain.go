package main

import "fmt"

func main() {
	bt1 := MakeBTreeNode()
	bt2 := MakeBTreeNode()
	bt3 := MakeBTreeNode()
	bt4 := MakeBTreeNode()
	bt5 := MakeBTreeNode()

	bt1.SetData(1)
	bt2.SetData(2)
	bt3.SetData(3)
	bt4.SetData(4)
	bt5.SetData(5)

	bt1.MakeLeftSubTree(bt2)
	bt1.MakeRightSubTree(bt3)
	bt2.MakeLeftSubTree(bt4)
	bt2.MakeRightSubTree(bt5)

	InorderTraverse(bt1, ShowIntData)
	fmt.Println("====")

	DeleteTree(&bt1.left)

	PreorderTraverse(bt1, ShowIntData)
	// fmt.Println("====")
	// PostorderTraverse(bt1, ShowIntData)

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

func ShowIntData(data int) {
	fmt.Printf("%d \n", data)
}

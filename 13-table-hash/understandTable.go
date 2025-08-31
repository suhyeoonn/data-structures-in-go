package main

import "fmt"

type _EmpInfo struct {
	empNum int
	age    int
}

func understandTable() {

	var empInfoArr [1000]EmpInfo
	var ei EmpInfo
	var eNum int

	fmt.Printf("사번과 나이 입력:")
	fmt.Scanf("%d %d", &ei.empNum, &(ei.age))
	empInfoArr[ei.empNum] = ei

	fmt.Printf("확인하고픈 직원의 사번 입력: ")
	fmt.Scanf("%d", &eNum)

	ei = empInfoArr[eNum]
	fmt.Printf("사번 %d, 나이 %d \n", ei.empNum, ei.age)

}

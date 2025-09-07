package main

import "fmt"

type EmpInfo struct {
	empNum int
	age    int
}

func GetHashValue(empNum int) int {
	return empNum % 100
}

func tableHashFunction() {

	var empInfoArr [100]EmpInfo

	emp1 := EmpInfo{20120003, 42}
	emp2 := EmpInfo{20130012, 33}
	emp3 := EmpInfo{20170049, 27}

	var r1, r2, r3 EmpInfo

	// 키를 인덱스 값으로 이용해서 저장
	empInfoArr[GetHashValue(emp1.empNum)] = emp1
	empInfoArr[GetHashValue(emp2.empNum)] = emp2
	empInfoArr[GetHashValue(emp3.empNum)] = emp3

	fmt.Println(GetHashValue(emp3.empNum))

	// 키를 인덱스 값으로 이용해서 탐색
	r1 = empInfoArr[GetHashValue(20120003)]
	r2 = empInfoArr[GetHashValue(20130012)]
	r3 = empInfoArr[GetHashValue(20170049)]

	// 탐색 결과 확인
	fmt.Printf("사번 %d, 나이 %d \n", r1.empNum, r1.age)
	fmt.Printf("사번 %d, 나이 %d \n", r2.empNum, r2.age)
	fmt.Printf("사번 %d, 나이 %d \n", r3.empNum, r3.age)

}

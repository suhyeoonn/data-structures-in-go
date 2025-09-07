package main

import "fmt"

type Person struct {
	ssn  int // 주민등록번호
	name string
	addr string
}

func GetSSN(p *Person) int {
	return p.ssn
}
func ShowPerInfo(p *Person) {
	fmt.Printf("주민등록번호: %d\n", p.ssn)
	fmt.Printf("이름: %s \n", p.name)
	fmt.Printf("주소: %s \n", p.addr)
}
func MakePersonData(ssn int, name, addr string) *Person {
	return &Person{ssn: ssn, name: name, addr: addr}
}

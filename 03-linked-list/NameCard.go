package main

import "fmt"

type NameCard struct {
	name  string
	phone string
}

// NameCard 구조체 변수의 동적 할당 및 초기화 후 주소값 반환
func NewNameCard(name string, phone string) *NameCard {
	return &NameCard{
		name:  name,
		phone: phone,
	}
}

func ShowNameCardInfo(nc *NameCard) {
	fmt.Printf("name: %s, phone: %s \n", nc.name, nc.phone)
}

func NameCompare(nc *NameCard, name string) int {
	if name == nc.name {
		return 0
	}

	return -1
}

func ChangePhoneNum(nc *NameCard, phone string) {
	nc.phone = phone
}

func main() {
	list := ListInit()

	list.LInsert(NewNameCard("E", "111"))
	list.LInsert(NewNameCard("H", "222"))
	list.LInsert(NewNameCard("J", "333"))

	var data LData
	if list.LFirst(&data) {
		if data.name == "J" {
			ShowNameCardInfo(data)
			ChangePhoneNum(data, "010")
		}

		for list.LNext(&data) {
			if data.name == "J" {
				ShowNameCardInfo(data)
				ChangePhoneNum(data, "010")
			}
		}
	}

	if list.LFirst(&data) {
		if NameCompare(data, "E") == 0 {
			list.LRemove()
		}

		for list.LNext(&data) {
			if NameCompare(data, "E") == 0 {
				list.LRemove()
			}
		}
	}

	fmt.Printf("남아 있는 사람: %d\n", list.LCount())

	if list.LFirst(&data) {
		ShowNameCardInfo(data)
		for list.LNext(&data) {
			ShowNameCardInfo(data)
		}
	}
}

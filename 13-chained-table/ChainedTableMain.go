package main

func MyHashFunc(k Key) int {
	return int(k) % 100
}

func main() {
	var myTbl Table
	var np *Person
	var sp *Person
	var rp *Person

	TBLInit(&myTbl, MyHashFunc)

	np = MakePersonData(900254, "Lee", "Seoul")
	TBLInsert(&myTbl, Key(GetSSN(np)), np)

	np = MakePersonData(900139, "KIM", "Jeju")
	TBLInsert(&myTbl, Key(GetSSN(np)), np)

	np = MakePersonData(900827, "HAN", "Kangwon")
	TBLInsert(&myTbl, Key(GetSSN(np)), np)

	sp = TBLSearch(&myTbl, 900254)
	if sp != nil {
		ShowPerInfo(sp)
	}

	sp = TBLSearch(&myTbl, 900139)
	if sp != nil {
		ShowPerInfo(sp)
	}

	sp = TBLSearch(&myTbl, 900827)
	if sp != nil {
		ShowPerInfo(sp)
	}

	rp = TBLDelete(&myTbl, 900254)
	if rp != nil {
		rp = nil
	}

	rp = TBLDelete(&myTbl, 900139)
	if rp != nil {
		rp = nil
	}

	rp = TBLDelete(&myTbl, 900827)
	if rp != nil {
		rp = nil
	}
}

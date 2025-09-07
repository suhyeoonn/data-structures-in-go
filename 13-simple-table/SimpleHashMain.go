package main

func MyHashFunc(key Key) int {
	return int(key) % 100
}

func main() {
	var myTbl Table

	TBLInit(&myTbl, MyHashFunc)

	np := MakePersonData(20120003, "Lee", "Seoul")
	TBLInsert(&myTbl, Key(GetSSN(np)), np)

	np = MakePersonData(20130012, "KIM", "Jeju")
	TBLInsert(&myTbl, Key(GetSSN(np)), np)

	np = MakePersonData(20170049, "HAN", "Kangwon")
	TBLInsert(&myTbl, Key(GetSSN(np)), np)

	sp := TBLSearch(&myTbl, 20120003)
	if sp != nil {
		ShowPerInfo(sp)
	}

	sp = TBLSearch(&myTbl, 20120012)
	if sp != nil {
		ShowPerInfo(sp)
	}

	sp = TBLSearch(&myTbl, 20170049)
	if sp != nil {
		ShowPerInfo(sp)
	}

	rp := TBLDelete(&myTbl, 20120003)
	if rp != nil {
		rp = nil
	}

	rp = TBLDelete(&myTbl, 20120012)
	if rp != nil {
		rp = nil
	}

	rp = TBLDelete(&myTbl, 20170049)
	if rp != nil {
		rp = nil
	}
}

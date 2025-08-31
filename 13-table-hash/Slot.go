package main

type Key int
type Value *Person

type SlotStatus int

const (
	EMPTY   SlotStatus = iota // 0
	DELETED                   // 1
	INUSE                     // 2
)

type Slot struct {
	key    Key
	val    Value
	status SlotStatus
}

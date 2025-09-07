package main

type Key int
type Value *Person

type SlotStatus int

type Slot struct {
	key Key
	val Value
}

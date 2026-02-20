package main

type ItemType int

const (
	Category ItemType = iota
	Task
)

type Status int

const (
	StatusNormal Status = iota
	StatusDone
	StatusCancelled
	StatusPaused
	StatusUrgent
)

type Item struct {
	File   string
	Type   ItemType
	Status Status
	Raw    string
}

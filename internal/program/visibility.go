package program

// Visibility says whether a program is offered to the user. A private one is
// left out of listings, typically because it is only a base to inherit from.
type Visibility int

const (
	Public Visibility = iota
	Private
)

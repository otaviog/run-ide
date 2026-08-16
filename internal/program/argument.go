package program

type Argument struct {
	Value string
}

type FsItemType int

const (
	File FsItemType = iota
	Directory
)

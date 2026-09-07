package program

type ArgumentType int

const (
	String ArgumentType = iota
	Int
	File
	Directory
)

type Argument struct {
	DefaultValues []string
	Type          ArgumentType
	Description   string
}

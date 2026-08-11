package runide

type OperatingSystem int

const (
	AnyOS OperatingSystem = iota
	Linux
	Windows
	MacOs
)

type FileDefinition struct {
	Line int
	File string
}

type Program struct {
	Inherit    string
	Name       string
	Os         OperatingSystem
	Path       string
	Args       []string
	Cwd        string
	EnvAppend  []string
	Env        []string
	Definition FileDefinition
}

type FsItemType int

const (
	File FsItemType = iota
	Directory
)

type Argument struct {
	DefaultValue string
	FilenameExt  *string
	Node         FsItemType
}

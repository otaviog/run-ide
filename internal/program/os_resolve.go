package program

import (
	"fmt"
	"runtime"
)

// ResolveOS keeps the programs that target the host OS, plus the ones that
// declare no OS at all (AnyOS, the zero value).
func ResolveOS(programs []Program) (compatible []Program, err error) {
	hostOs, err := currentOS()
	if err != nil {
		return nil, err
	}

	for _, program := range programs {
		if program.Os == hostOs || program.Os == AnyOS {
			compatible = append(compatible, program)
		}
	}
	return compatible, nil
}

func currentOS() (OperatingSystem, error) {
	switch runtime.GOOS {
	case "windows":
		return Windows, nil
	case "darwin":
		return MacOs, nil
	case "linux":
		return Linux, nil
	default:
		return AnyOS, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

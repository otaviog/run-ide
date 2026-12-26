package runide

// AddDefaultVariables sets the variables every project has. workspaceFolder is
// the name launch.json uses for the same directory.
func AddDefaultVariables(vt *VariableTable, workingDir string) {
	vt.SetVariable("workspaceRoot", workingDir)
	vt.SetVariable("workspaceFolder", workingDir)
}

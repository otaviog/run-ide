package runide

func AddDefaultVariables(vt *VariableTable, workingDir string) {
	vt.SetVariable("workspaceRoot", workingDir)
}

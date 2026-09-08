package runide

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"run-ide/internal/program"
)

// RunnerEmacsDAP hands a target off to an already-running Emacs instead of
// debugging it itself: it resolves the program, then asks Emacs's own
// dap-mode -- which already speaks DAP to lldb/gdb/delve -- to start the
// session, via `emacsclient --eval`. run-ide never implements the DAP
// protocol for this path; it only produces the launch parameters and hands
// them across.
//
// The Emacs side needs a matching function defined once, e.g. in init.el:
//
//	(defun run-ide-debug (payload)
//	  (let* ((config (json-parse-string payload :object-type 'plist))
//	         (adapter (plist-get config :adapter)))
//	    (pcase adapter
//	      ("lldb" (dap-debug (list :type "lldb-vscode"
//	                                :request "launch"
//	                                :program (plist-get config :program)
//	                                :args (append (plist-get config :args) nil)
//	                                :cwd (plist-get config :cwd))))
//	      (_ (error "run-ide-debug: unsupported adapter %s" adapter)))))
//
// Run hands off and returns once the emacsclient call completes -- it does
// not wait for the debug session itself to end, so its RunStatus reflects
// whether the handoff succeeded, not the debuggee's eventual exit code.
type RunnerEmacsDAP struct{}

// emacsDebugFunction is the elisp function emacsclient invokes. Its name and
// the emacsDebugPayload field names are the contract with the Emacs-side
// function documented above; keep them in sync.
const emacsDebugFunction = "run-ide-debug"

type emacsDebugPayload struct {
	// Adapter selects the elisp side's dap-mode template. lldb is the only
	// one run-ide resolves programs for today; a Program-level field to pick
	// others (gdb, delve) can replace this default once one is needed.
	Adapter string            `json:"adapter"`
	Program string            `json:"program"`
	Args    []string          `json:"args"`
	Cwd     string            `json:"cwd"`
	Env     map[string]string `json:"env,omitempty"`
}

func (r RunnerEmacsDAP) Run(prog program.Program) (RunStatus, error) {
	payload := emacsDebugPayload{
		Adapter: "lldb",
		Program: prog.Path,
		Args:    prog.Args,
		Cwd:     prog.Cwd,
		Env:     prog.Env,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return RunError, fmt.Errorf("marshal debug payload: %w", err)
	}

	form := fmt.Sprintf("(%s %s)", emacsDebugFunction, elispStringLiteral(string(body)))

	cmd := exec.Command("emacsclient", "--eval", form)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// emacsclient's own stderr already says exactly what's wrong -- most
	// commonly "can't find socket; have you started the server?" when no
	// Emacs daemon is running -- so it is surfaced verbatim rather than
	// replaced with a generic message.
	if err := cmd.Run(); err != nil {
		return RunError, fmt.Errorf("emacsclient --eval %s: %w: %s", emacsDebugFunction, err, strings.TrimSpace(stderr.String()))
	}

	return RunStatus(0), nil
}

// elispStringLiteral quotes s as an elisp string literal, escaping the two
// characters elisp's own string reader treats specially.
func elispStringLiteral(s string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
	return `"` + escaped + `"`
}

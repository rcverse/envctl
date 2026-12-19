package main

import (
	"github.com/rcverse/envctl/internal/render"

	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Exit codes: 0 success; 1 usage, validation, cancellation, timeout or
// user-action failure; 2 system or Keychain failure; 3 is reserved for a
// future non-blocking human-action request. Blocking ask never emits it.
const (
	exitOK     = 0
	exitUsage  = 1
	exitSystem = 2
	exitHuman  = 3
)

// cliError carries the exit code a failure maps to. Messages must be
// names-only: they name the offending command or credential, never a value.
type cliError struct {
	code int
	msg  string
}

func (e *cliError) Error() string { return e.msg }

func failf(code int, format string, args ...any) *cliError {
	return &cliError{code: code, msg: "envctl: " + fmt.Sprintf(format, args...)}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	args, controls, err := parseGlobalControls(args, os.LookupEnv)
	state := resolveCallerRender(args, controls.mode, stdout)
	if err != nil {
		return exitErrRender(err, stderr, state)
	}
	if writeRootInfo(stdout, state, args) {
		return exitOK
	}
	if len(args) > 0 && args[0] == "load" {
		return exitErrRender(runErr(nil, nil, args, stdout, stderr, state, controls.noInteraction), stderr, state)
	}
	cfg, err := LoadConfig()
	if err != nil {
		return exitErrRender(err, stderr, state)
	}
	return exitErrRender(runErr(NewStore(cfg), NewEntry(), args, stdout, stderr, state, controls.noInteraction), stderr, state)
}

// runStore is the test entry point for an explicitly supplied store.
func runStore(s *Store, args []string, stdout, stderr io.Writer) int {
	return runStoreEntry(s, NewEntry(), args, stdout, stderr)
}

// runStoreEntry is the test seam for entry-dependent commands: it runs
// envctl against an explicit store and entry, so tests drive the
// synthetic launcher while production supplies NewEntry (Decision 3).
func runStoreEntry(s *Store, e *Entry, args []string, stdout, stderr io.Writer) int {
	args, controls, err := parseGlobalControls(args, os.LookupEnv)
	state := resolveCallerRender(args, controls.mode, stdout)
	if err != nil {
		return exitErrRender(err, stderr, state)
	}
	return exitErrRender(runErr(s, e, args, stdout, stderr, state, controls.noInteraction), stderr, state)
}

func resolveCallerRender(args []string, mode renderMode, stdout io.Writer) renderState {
	state := resolveRender(mode, terminalFile(os.Stdin), terminalWriter(stdout), os.LookupEnv)
	state.preserveDiagnostics = len(args) > 1 && args[0] == "list" && slices.Contains(args[1:], "--json")
	return state
}

func exitErrRender(err error, stderr io.Writer, state renderState) int {
	if err == nil {
		return exitOK
	}
	if code, ok := err.(childExitCode); ok {
		return int(code)
	}
	if ce, ok := err.(*cliError); ok {
		if state.enabled {
			writeError(stderr, state, ce.msg)
		} else {
			fmt.Fprintln(stderr, ce.msg)
		}
		return ce.code
	}
	if state.enabled {
		writeError(stderr, state, "envctl: "+err.Error())
	} else {
		fmt.Fprintln(stderr, "envctl: "+err.Error())
	}
	return exitSystem
}

func writeError(w io.Writer, state renderState, message string) {
	r := render.New(w, state.colour)
	r.Header("error", "Command failed")
	r.Section("✧", "Result")
	lines := strings.Split(message, "\n")
	lines[0] = strings.TrimPrefix(lines[0], "envctl: ")
	for i := 1; i < len(lines); i++ {
		lines[i] = strings.TrimSpace(lines[i])
	}
	if state.preserveDiagnostics {
		r.Message(render.Fail, lines[0], strings.Join(lines[1:], " "))
		return
	}
	r.Message(render.Fail, lines[0], "")
	for _, line := range lines[1:] {
		if line != "" {
			r.Line("    " + line)
		}
	}
}

func writeRootInfo(stdout io.Writer, state renderState, args []string) bool {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(stdout, "envctl "+envctlVersion)
		return true
	}
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		writeHelp(stdout, state, "", rootHelp)
		return true
	}
	return false
}

func runErr(s *Store, e *Entry, args []string, stdout, stderr io.Writer, state renderState, noInteraction bool) error {
	if writeRootInfo(stdout, state, args) {
		return nil
	}
	if len(args) == 2 && (args[1] == "-h" || args[1] == "--help") {
		if text, ok := commandHelp(args[0]); ok {
			writeHelp(stdout, state, args[0], text)
			return nil
		}
	}
	if noInteraction {
		switch args[0] {
		case "set", "ask", "peek":
			return failf(exitUsage, "%s requires interaction in a fresh terminal window", args[0])
		}
	}
	switch args[0] {
	case "set":
		return mutationFreshnessResult(s, stderr, state, cmdSetRender(s, e, args[1:], stdout, state))
	case "ask":
		return mutationFreshnessResult(s, stderr, state, cmdAskRender(s, e, args[1:], stdout, state))
	case "peek":
		return cmdPeekRender(s, e, args[1:], stdout, state)
	case "skill":
		return cmdSkillRender(args[1:], stdout, state, noInteraction)
	case "list":
		return cmdListRender(s, args[1:], stdout, state)
	case "hide", "unhide":
		return mutationFreshnessResult(s, stderr, state, cmdPolicy(s, args[0], args[1:], stdout, state))
	case "remove":
		return mutationFreshnessResult(s, stderr, state, cmdRemove(s, args[1:], stdout, state, noInteraction, e.timeout))
	case "export":
		return cmdExportRender(s, args[1:], stdout, stderr, state)
	case "run":
		return cmdRun(s, args[1:], stdout, stderr, state)
	case "backup":
		return cmdBackupRender(s, args[1:], stdout, state, noInteraction)
	case "load":
		return cmdLoadRender(args[1:], stdout, stderr, state, noInteraction)
	case "restore":
		return cmdRestoreRender(s, args[1:], stdout, stderr, state, noInteraction)
	case "doctor":
		return cmdDoctorRender(s, args[1:], stdout, state)
	case "manifest":
		return cmdManifestRender(s, args[1:], stdout, state)
	}
	return failf(exitUsage, "unknown command %q\n  envctl --help", args[0])
}

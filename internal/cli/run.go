package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

// Exit codes: 0 success; 1 usage, validation, cancellation, timeout or
// user-action failure; 2 system or Keychain failure; 3 is reserved for a
// future non-blocking human-action request. Blocking ask never emits it.
const (
	exitOK     = 0
	exitUsage  = exit.Usage
	exitSystem = exit.System
	exitHuman  = 3
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == maskCommand {
		return runMaskReader(args[1:])
	}
	args, controls, err := parseGlobalControls(args, os.LookupEnv)
	state := resolveCallerRender(controls.mode, stdout, stderr)
	if err != nil {
		return exitErrRender(err, stderr, state)
	}
	if !showsHome(args, state) && writeRootInfo(stdout, state, args) {
		return exitOK
	}
	if len(args) > 0 && args[0] == "load" {
		return exitErrRender(runErr(nil, nil, args, stdout, stderr, state, controls.noInteraction), stderr, state)
	}
	cfg, err := store.LoadConfig()
	if err != nil {
		return exitErrRender(err, stderr, state)
	}
	return runCommand(store.New(cfg), NewEntry(), args, stdout, stderr, state, controls.noInteraction)
}

func showsHome(args []string, state renderState) bool {
	return len(args) == 0 && state.enabled && homeSupported
}

// runCommand runs one command. Without one, the home page can choose it.
func runCommand(s *store.Store, e *Entry, args []string, stdout, stderr io.Writer, state renderState, noInteraction bool) int {
	if showsHome(args, state) {
		if args = home(s, stdout, state, noInteraction); args == nil {
			return exitOK
		}
		state.atHome = true
	}
	return exitErrRender(runErr(s, e, args, stdout, stderr, state, noInteraction), stderr, state)
}

// runStore is the test entry point for an explicitly supplied store.
func runStore(s *store.Store, args []string, stdout, stderr io.Writer) int {
	return runStoreEntry(s, NewEntry(), args, stdout, stderr)
}

// runStoreEntry is the test seam for entry-dependent commands: it runs
// envctl against an explicit store and entry, so tests drive the
// synthetic launcher while production supplies NewEntry (Decision 3).
func runStoreEntry(s *store.Store, e *Entry, args []string, stdout, stderr io.Writer) int {
	args, controls, err := parseGlobalControls(args, os.LookupEnv)
	state := resolveCallerRender(controls.mode, stdout, stderr)
	if err != nil {
		return exitErrRender(err, stderr, state)
	}
	return runCommand(s, e, args, stdout, stderr, state, controls.noInteraction)
}

func resolveCallerRender(mode renderMode, stdout, stderr io.Writer) renderState {
	state := resolveRender(mode, terminalFile(os.Stdin), terminalWriter(stdout), os.LookupEnv).onPage(stdout, stderr)
	state.bareErrors = terminalWriter(stdout) && !terminalWriter(stderr)
	return state
}

func exitErrRender(err error, stderr io.Writer, state renderState) int {
	if err == nil {
		return exitOK
	}
	if code, ok := err.(childExitCode); ok {
		return int(code)
	}
	code := exitSystem
	message := "envctl: " + err.Error()
	if ce, ok := err.(*exit.Error); ok {
		code, message = ce.Code, ce.Message
	}
	if state.enabled {
		kind, text, details := attended(err)
		page := state.errorPage(stderr)
		page.Title("error", "")
		page.Message(kind, text, details...)
	} else {
		fmt.Fprintln(stderr, message)
	}
	return code
}

func writeRootInfo(stdout io.Writer, state renderState, args []string) bool {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(stdout, "envctl "+envctlVersion)
		return true
	}
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || len(args) == 1 && args[0] == "help" {
		writeHelp(stdout, state, "", rootHelp)
		return true
	}
	if len(args) == 2 && args[0] == "help" {
		text, ok := commandHelp(args[1])
		if args[1] == "all" {
			text, ok = fullHelp, true
		}
		if ok {
			writeHelp(stdout, state, args[1], text)
		}
		return ok
	}
	return false
}

func runErr(s *store.Store, e *Entry, args []string, stdout, stderr io.Writer, state renderState, noInteraction bool) error {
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
			refusal := exit.New(exitUsage, "%s requires interaction in a fresh terminal window", args[0])
			if args[0] == "set" {
				refusal.Say("You type the key yourself, so set cannot run with --no-interaction.")
			}
			return refusal
		}
	}
	switch args[0] {
	case "set":
		if _, _, err := entryArgs("set", args[1:]); err == nil && asksHere(stdout, state) {
			return setHere(s, e, args[1:], stdout, stderr, state)
		}
		return mutationFreshnessResult(s, stderr, state, cmdSetRender(s, e, args[1:], stdout, state))
	case "ask":
		return mutationFreshnessResult(s, stderr, state, cmdAskRender(s, e, args[1:], stdout, state))
	case "peek":
		return cmdPeekRender(s, e, args[1:], stdout, state)
	case "skill":
		return cmdSkillRender(args[1:], stdout, state, noInteraction)
	case "list":
		return cmdListRender(s, args[1:], stdout, state)
	case "scope":
		return mutationFreshnessResult(s, stderr, state, cmdScope(s, args[1:], stdout, state))
	case "hide", "unhide":
		return mutationFreshnessResult(s, stderr, state, cmdPolicy(s, args[0], args[1:], stdout, state))
	case "remove":
		return mutationFreshnessResult(s, stderr, state, cmdRemove(s, args[1:], stdout, state, noInteraction, e.timeout))
	case "migrate":
		return cmdMigrate(s, args[1:], stdout, state, noInteraction)
	case "scan":
		return cmdScan(s, args[1:], stdout, state, noInteraction)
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
	typed := args[0]
	if typed == "help" && len(args) > 1 {
		typed = args[1]
	}
	if near := nearCommand(typed); near != "" {
		return exit.New(exitUsage, "unknown command %q\n  Did you mean envctl %s?\n  envctl --help", typed, near)
	}
	return exit.New(exitUsage, "unknown command %q\n  envctl --help", typed)
}

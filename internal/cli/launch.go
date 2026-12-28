package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/exit"
)

// Launcher opens a fresh, frontmost terminal window running the given
// entry script, per Decision 2. The script path is names-only. Launch
// returns once the window is requested; the script itself signals
// completion through the result files, so Launch never waits for entry.
type Launcher interface {
	Launch(script string) error
}

// newEntryLauncher builds the production launcher. Acceptance builds swap
// it for one that can return the synthetic test launcher (acceptance.go),
// per Decision 3; the shipped binary always gets the macOS launcher.
var newEntryLauncher = func() Launcher { return newMacLauncher() }

var entryTimeout = 5 * time.Minute

// NewEntry builds the production Entry: the macOS terminal launcher and
// the five-minute limit, per Decision 2.
func NewEntry() *Entry {
	return &Entry{launcher: newEntryLauncher(), timeout: entryTimeout, poll: 25 * time.Millisecond}
}

// macLauncher launches through /usr/bin/open: Ghostty first, Terminal.app
// as the floor (Decision 2). open's own failure is the availability
// check, so Ghostty is found wherever LaunchServices has it registered.
// prefer is ENVCTL_TERMINAL: "" or "auto" for the default chain,
// "ghostty" or "terminal" to force one terminal — the non-secret test
// selection the owner's Terminal.app poke uses (A10). Nothing is stored.
type macLauncher struct {
	openBin string
	prefer  string
}

func newMacLauncher() *macLauncher {
	return &macLauncher{openBin: "/usr/bin/open", prefer: os.Getenv("ENVCTL_TERMINAL")}
}

func (l *macLauncher) Launch(script string) error {
	// Ghostty's documented CLI route is `open -n -a Ghostty.app --args -e
	// command` (its own --help: launching the binary directly is
	// unsupported on macOS); Terminal.app opens the .command script in a
	// fresh window.
	ghostty := func() error {
		return l.open("Ghostty", "-n", "-a", "Ghostty.app", "--args", "-e", script)
	}
	terminal := func() error {
		return l.open("Terminal.app", "-a", "Terminal.app", script)
	}
	switch l.prefer {
	case "", "auto":
		if err := ghostty(); err == nil {
			return nil
		}
	case "ghostty":
		return ghostty()
	case "terminal":
	default:
		return exit.New(exitUsage, "ENVCTL_TERMINAL must be auto, ghostty or terminal, got %q", l.prefer)
	}
	return terminal()
}

// open asks LaunchServices for one fresh window running the script; its
// failure is names-only.
func (l *macLauncher) open(terminal string, args ...string) error {
	cmd := exec.Command(l.openBin, args...)
	// Ctrl-C is for envctl. If it ended this program too, envctl would take that for a terminal it does not have.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cannot open a %s window", terminal)
	}
	return nil
}

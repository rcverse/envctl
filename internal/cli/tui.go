package cli

import (
	"io"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"golang.org/x/term"
)

func terminalFile(file *os.File) bool {
	if file == nil {
		return false
	}
	return term.IsTerminal(int(file.Fd()))
}

func terminalWriter(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && terminalFile(file)
}

type renderMode int

const (
	renderAuto renderMode = iota
	renderAlways
	renderNever
)

type renderState struct {
	enabled bool
	colour  render.ColourMode
	page    render.Page              // this run's one page, when enabled
	shown   func() render.ColourMode // the colours the page has, once the terminal has said what its background is
	atHome  bool                     // the home page chose this command

	bareErrors bool // errors go to a file while the page is on a terminal
}

// onPage gives the state its page. Text wraps at the width of the terminal that shows it.
func (s renderState) onPage(stdout io.Writer, others ...io.Writer) renderState {
	s.shown = sync.OnceValue(func() render.ColourMode {
		if terminal, ok := stdout.(*os.File); ok && s.colour == render.Colour256 && terminalFile(terminal) {
			return terminalColours(terminal)
		}
		return s.colour
	})
	s.page = render.NewPage(stdout, s.shown, func() int {
		for _, w := range append([]io.Writer{stdout}, others...) {
			if file, ok := w.(*os.File); ok {
				if width, _, err := term.GetSize(int(file.Fd())); err == nil {
					return width
				}
			}
		}
		return 0
	})
	return s
}

// errorPage is the page for what goes to stderr. A file gets the words without the colours.
func (s renderState) errorPage(stderr io.Writer) render.Page {
	if s.bareErrors {
		stderr = colourless{stderr}
	}
	return s.page.On(stderr)
}

type colourless struct{ io.Writer }

var colourCode = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func (w colourless) Write(text []byte) (int, error) {
	if _, err := w.Writer.Write(colourCode.ReplaceAll(text, nil)); err != nil {
		return 0, err
	}
	return len(text), nil
}

type globalControls struct {
	mode          renderMode
	noInteraction bool
}

func parseGlobalControls(args []string, lookupEnv func(string) (string, bool)) ([]string, globalControls, error) {
	var controls globalControls
	cleaned := make([]string, 0, len(args))
	explicit := false
	for i, arg := range args {
		if arg == "--" {
			cleaned = append(cleaned, args[i:]...)
			break
		}
		switch arg {
		case "--tui":
			controls.mode, explicit = renderAlways, true
		case "--no-tui":
			controls.mode, explicit = renderNever, true
		case "--no-interaction":
			controls.noInteraction = true
		default:
			cleaned = append(cleaned, arg)
		}
	}
	if !explicit {
		value, _ := lookupEnv("ENVCTL_TUI")
		switch value {
		case "", "auto":
		case "always":
			controls.mode = renderAlways
		case "never":
			controls.mode = renderNever
		default:
			return nil, controls, exit.New(exitUsage, "ENVCTL_TUI must be auto, always or never")
		}
	}
	return cleaned, controls, nil
}

func resolveRender(mode renderMode, inputTerminal, outputTerminal bool, lookupEnv func(string) (string, bool)) renderState {
	term, _ := lookupEnv("TERM")
	_, ci := lookupEnv("CI")
	_, noColour := lookupEnv("NO_COLOR")
	enabled := false
	switch mode {
	case renderAlways:
		enabled = true
	case renderAuto:
		enabled = inputTerminal && outputTerminal && term != "dumb" && !ci
	}
	colour := render.Basic
	if strings.Contains(term, "256color") {
		colour = render.Colour256
	}
	if !enabled || term == "dumb" || noColour {
		colour = render.None
	}
	return renderState{enabled: enabled, colour: colour}
}

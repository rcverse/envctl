package cli

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
)

func lookupFrom(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	}
}

func TestGlobalTUI(t *testing.T) {
	for _, tt := range []struct {
		name     string
		args     []string
		envValue string
		wantArgs []string
		wantMode renderMode
	}{
		{name: "flag before command", args: []string{"--tui", "list", "--json"}, wantArgs: []string{"list", "--json"}, wantMode: renderAlways},
		{name: "flag after command", args: []string{"list", "--no-tui", "--json"}, wantArgs: []string{"list", "--json"}, wantMode: renderNever},
		{name: "last flag wins", args: []string{"--no-tui", "list", "--tui"}, wantArgs: []string{"list"}, wantMode: renderAlways},
		{name: "flag overrides environment", args: []string{"--tui", "list"}, envValue: "never", wantArgs: []string{"list"}, wantMode: renderAlways},
		{name: "environment forces", args: []string{"list"}, envValue: "always", wantArgs: []string{"list"}, wantMode: renderAlways},
		{name: "environment suppresses", args: []string{"list"}, envValue: "never", wantArgs: []string{"list"}, wantMode: renderNever},
		{name: "default auto", args: []string{"list"}, wantArgs: []string{"list"}, wantMode: renderAuto},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args, controls, err := parseGlobalControls(tt.args, lookupFrom(map[string]string{"ENVCTL_TUI": tt.envValue}))
			if err != nil {
				t.Fatalf("parseGlobalControls: %v", err)
			}
			if !reflect.DeepEqual(args, tt.wantArgs) || controls.mode != tt.wantMode {
				t.Errorf("parseGlobalControls() = %v, %v; want %v, %v", args, controls.mode, tt.wantArgs, tt.wantMode)
			}
		})
	}
	t.Run("invalid environment", func(t *testing.T) {
		_, _, err := parseGlobalControls([]string{"list"}, lookupFrom(map[string]string{"ENVCTL_TUI": "sometimes"}))
		ce, ok := err.(*exit.Error)
		if !ok || ce.Code != exitUsage || ce.Message != "envctl: ENVCTL_TUI must be auto, always or never" {
			t.Errorf("invalid ENVCTL_TUI error = %#v, want names-only usage guidance", err)
		}
	})
	t.Run("flag overrides invalid environment", func(t *testing.T) {
		_, controls, err := parseGlobalControls([]string{"--tui", "list"}, lookupFrom(map[string]string{"ENVCTL_TUI": "sometimes"}))
		if err != nil || controls.mode != renderAlways {
			t.Errorf("explicit flag: mode=%v err=%v, want forced rendering", controls.mode, err)
		}
	})
	t.Run("global controls select output surface", func(t *testing.T) {
		s, _ := newFakeStore(t)
		setForListExport(t, s, "ZEBRA", "zebra-synthetic-value")
		setForListExport(t, s, "ALPHA", "alpha-synthetic-value")
		t.Setenv("ENVCTL_TUI", "always")
		t.Setenv("NO_COLOR", "1")
		for _, tt := range []struct {
			args     []string
			rendered bool
		}{
			{args: []string{"list"}, rendered: true},
			{args: []string{"--tui", "list"}, rendered: true},
			{args: []string{"list", "--no-tui"}},
		} {
			code, stdout, stderr := runStoreCapture(s, tt.args...)
			if code != exitOK || stderr != "" {
				t.Errorf("%v: exit %d, stderr %q", tt.args, code, stderr)
				continue
			}
			if tt.rendered {
				for _, want := range []string{"✦ ENVCTL / LIST", "2 stored credentials", "  ALPHA\n  ZEBRA\n"} {
					if !strings.Contains(stdout, want) {
						t.Errorf("%v: rendered stdout missing %q: %q", tt.args, want, stdout)
					}
				}
			} else if stdout != "ALPHA\nZEBRA\n" {
				t.Errorf("%v: stdout %q, want unchanged plain output", tt.args, stdout)
			}
		}
	})
}

func TestTerminalRejectsPipesAndNullDevice(t *testing.T) {
	readEnd, writeEnd, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer readEnd.Close()
	defer writeEnd.Close()
	null, err := os.Open("/dev/null")
	if err != nil {
		t.Fatalf("open /dev/null: %v", err)
	}
	defer null.Close()
	for name, file := range map[string]*os.File{"pipe reader": readEnd, "pipe writer": writeEnd, "null device": null} {
		if terminalFile(file) {
			t.Errorf("%s was detected as a terminal", name)
		}
	}
}

func TestColourCapabilityAndNoColour(t *testing.T) {
	for _, tt := range []struct {
		name   string
		mode   renderMode
		env    map[string]string
		colour render.ColourMode
	}{
		{name: "basic fallback", mode: renderAuto, env: map[string]string{"TERM": "xterm"}, colour: render.Basic},
		{name: "NO_COLOR suppresses auto colour", mode: renderAuto, env: map[string]string{"TERM": "xterm-256color", "NO_COLOR": ""}, colour: render.None},
		{name: "NO_COLOR suppresses forced colour", mode: renderAlways, env: map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1"}, colour: render.None},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveRender(tt.mode, true, true, lookupFrom(tt.env))
			if !got.enabled {
				t.Fatal("rendering structure was suppressed, want only colour suppressed")
			}
			if got.colour != tt.colour {
				t.Errorf("colour = %v, want %v", got.colour, tt.colour)
			}
		})
	}
}

func TestRenderModeOverridesAndSuppression(t *testing.T) {
	for _, tt := range []struct {
		name    string
		mode    renderMode
		env     map[string]string
		enabled bool

		colour render.ColourMode
	}{
		{name: "auto suppresses dumb terminal", mode: renderAuto, env: map[string]string{"TERM": "dumb"}},
		{name: "auto suppresses CI", mode: renderAuto, env: map[string]string{"TERM": "xterm-256color", "CI": ""}},
		{name: "never suppresses", mode: renderNever, env: map[string]string{"TERM": "xterm-256color"}},
		{name: "always forces structure without input", mode: renderAlways, env: map[string]string{"TERM": "xterm-256color"}, enabled: true, colour: render.Colour256},
		{name: "always ignores CI", mode: renderAlways, env: map[string]string{"TERM": "xterm-256color", "CI": "1"}, enabled: true, colour: render.Colour256},
		{name: "forced dumb terminal keeps structure without colour", mode: renderAlways, env: map[string]string{"TERM": "dumb"}, enabled: true, colour: render.None},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveRender(tt.mode, false, false, lookupFrom(tt.env))
			if got.enabled != tt.enabled || got.colour != tt.colour {
				t.Errorf("resolveRender() = %#v, want enabled=%v colour=%v", got, tt.enabled, tt.colour)
			}
		})
	}
}

func TestRenderModeAutoRequiresBothTerminals(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   bool
		output  bool
		enabled bool

		colour render.ColourMode
	}{
		{name: "both", input: true, output: true, enabled: true, colour: render.Colour256},
		{name: "input only", input: true, output: false, enabled: false, colour: render.None},
		{name: "output only", input: false, output: true, enabled: false, colour: render.None},
		{name: "neither", input: false, output: false, enabled: false, colour: render.None},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveRender(renderAuto, tt.input, tt.output, lookupFrom(map[string]string{"TERM": "xterm-256color"}))
			if got.enabled != tt.enabled || got.colour != tt.colour {
				t.Errorf("resolveRender() = %#v, want enabled=%v colour=%v", got, tt.enabled, tt.colour)
			}
		})
	}
}

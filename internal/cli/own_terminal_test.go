package cli

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

const (
	atMenu, atValue, atKeep = "choose this.", "\n  Value     ", "Ctrl-C cancels."
	marksOn, marksOff       = "\x1b[?2004h", "\x1b[?2004l" // round a paste
)

func plainMarks(screen string) string {
	return strings.NewReplacer(marksOn, "", marksOff, "").Replace(screen)
}

// One source holds the steps and the words, so whatever a person does, the terminal that set was started in shows what
// the window shows, between one title and one outcome.
func TestSetAsksHereAsTheWindowDoes(t *testing.T) {
	const key = "ky-Rr-synthetic-pasted-0123456789"
	chosen := menuStep{wait: atMenu, input: "\r"}
	typed := func(input string) menuStep { return menuStep{wait: atValue, input: input} }
	kept := menuStep{wait: atKeep, input: "\r"}
	for label, tc := range map[string]struct {
		steps []menuStep
		scope store.Policy // empty when nothing is saved
	}{
		"saved":                     {[]menuStep{chosen, typed(key + "\r"), kept}, store.Hidden},
		"for Shell":                 {[]menuStep{{wait: atMenu, input: arrowUp}, {wait: "> ◆ Shell", input: "\r"}, typed(key + "\r"), kept}, store.Export},
		"a marked paste":            {[]menuStep{chosen, typed("\x1b[200~" + key + "\n\x1b[201~"), {wait: "•", input: "\r"}, kept}, store.Hidden},
		"pasted at the menu":        {[]menuStep{{wait: atMenu, input: key + "\r"}, {wait: "First choose with", input: "\r"}, typed(key + "\r"), kept}, store.Hidden},
		"started again":             {[]menuStep{chosen, typed("another\r"), {wait: atKeep, input: "r"}, typed(key + "\r"), kept}, store.Hidden},
		"pasted at the question":    {[]menuStep{chosen, typed(key + "\r"), {wait: atKeep, input: "ky-again\n"}, after(300*time.Millisecond, "\r")}, store.Hidden},
		"nothing typed":             {[]menuStep{chosen, typed("\r")}, ""},
		"Ctrl-C at the menu":        {[]menuStep{{wait: atMenu, input: "\x03"}}, ""},
		"Escape at the menu":        {[]menuStep{{wait: atMenu, input: "\x1b"}}, ""},
		"Ctrl-C at the value":       {[]menuStep{chosen, typed("ky-\x03")}, ""},
		"Ctrl-C at the question":    {[]menuStep{chosen, typed(key + "\r"), {wait: atKeep, input: "\x03"}}, ""},
		"two lines":                 {[]menuStep{chosen, typed("\x1b[200~ky-one\nky-two\x1b[201~")}, ""},
		"a character it cannot use": {[]menuStep{chosen, typed("ky-\t")}, ""},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			_, window := promptOnATerminal(t, "", []string{"NO_COLOR=1"}, tc.steps...)
			f := newScreenFixture(t, false)
			here, code := f.run("set MY_TOKEN", []string{"ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=100"}, tc.steps...)
			window, here = plainMarks(window), plainMarks(here)

			window, closed := strings.CutSuffix(window, "\n    You can close this window.\n")
			at := strings.LastIndex(window, "\n") + 1
			window, words := window[:at], window[at:]
			if tc.scope != "" {
				words = "  ✓ Saved MY_TOKEN."
			}
			want := strings.Replace(window, "/ ENTRY", "/ SET", 1) + words + "\n"
			// The backup in this made-up home does not have the new key, which is said after every change.
			here, _, _ = strings.Cut(here, "  ⚠ Your last backup")
			if !closed || here != want {
				t.Errorf("here\n%s\nwant\n%s", here, want)
			}
			if (code == exitOK) != (tc.scope != "") || strings.Contains(here, "ky-") {
				t.Errorf("exit %d, screen\n%s", code, here)
			}
			value := ""
			if tc.scope != "" {
				value = key
			}
			f.wantSaved("MY_TOKEN", value, tc.scope)
		})
	}
}

func TestSetHereGoesToTheValueWhenTheScopeIsKnown(t *testing.T) {
	for args, want := range map[string]struct {
		title, saved string
		scope        store.Policy
	}{
		"NEW_KEY --scope shell": {"Save a key", "Saved NEW_KEY.", store.Export},
		"NEW_KEY --hide":        {"Save a key", "Saved NEW_KEY.", store.Hidden},
		"TWO_KEY":               {"Replace a key's value", "Saved the new value of TWO_KEY.", store.Hidden},
	} {
		t.Run(args, func(t *testing.T) {
			t.Parallel()
			f := newScreenFixture(t, false)
			screen, code := f.run("set "+args, []string{"ENVCTL_TERMINAL=none"}, menuStep{wait: atValue, input: "ky-synthetic\r"}, menuStep{wait: atKeep, input: "\r"})
			if code != exitOK || !strings.HasPrefix(screen, "✦ ENVCTL / SET\n  "+want.title+"\n\n◇ Key\n") || !strings.Contains(screen, "\n  ✓ "+want.saved+"\n") || strings.Contains(screen, "Choose") {
				t.Errorf("exit %d, screen\n%q", code, screen)
			}
			f.wantSaved(strings.Fields(args)[0], "ky-synthetic", want.scope)
		})
	}
}

func TestSetHereRunsOutOfTime(t *testing.T) {
	r := newFirstWindow(t, "set NEW_KEY", aroundWindow, "ENVCTL_TEST_WINDOW_LIMIT=700ms")
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: atMenu, input: "\r"}, menuStep{wait: atValue, input: "ky-"})
	if !strings.Contains(plainMarks(screen), "•••\n  ✗ Time ran out. Nothing was saved.\nexit 1\n") {
		t.Errorf("screen\n%q", screen)
	}
	r.clean(screen)
}

func TestTheHomePageAsksForTheKeyHere(t *testing.T) {
	r := newFirstWindow(t, "", aroundWindow, "ENVCTL_TEST_MIGRATE_COLUMNS=80")
	r.save("LOST_KEY")
	screen, _ := driveMenu(t, r.cmd, press(strings.Repeat(arrowDown, 2)+"\r"), menuStep{wait: "Name: ", input: "NEW_KEY\r"},
		menuStep{wait: atMenu, input: "\r"}, menuStep{wait: atValue, input: pastedKey + "\r"}, menuStep{wait: atKeep, input: "\r"})
	r.clean(screen)
	if !strings.Contains(screen, "✎ Name: NEW_KEY\n\n  Save a key\n\n◇ Key\n  NEW_KEY   new\n") || strings.Count(screen, "✦") != 1 {
		t.Errorf("screen\n%s", screen)
	}
	r.wantSaved("NEW_KEY", pastedKey, store.Hidden)
}

// ownTerminalRun runs set in a shell whose terminal is compared before and after, as the first window's tests do. A new
// window would leave the file "open".
type ownTerminalRun struct{ firstWindowRun }

func newOwnTerminal(t *testing.T, args, script string, env ...string) ownTerminalRun {
	t.Helper()
	r := ownTerminalRun{newFirstWindow(t, args, script, env...)}
	r.cmd.Env = append(r.cmd.Env, "ENVCTL_TEST_MIGRATE_PID="+filepath.Join(r.folder, "me"))
	return r
}

func (r ownTerminalRun) pid() int {
	pid := r.pidNow()
	if pid == 0 {
		r.t.Error("envctl did not start")
	}
	return pid
}

func (r ownTerminalRun) pidNow() int {
	raw, _ := os.ReadFile(filepath.Join(r.folder, "me"))
	pid, _ := strconv.Atoi(string(raw))
	return pid
}

func (r ownTerminalRun) sends(at string, sent syscall.Signal) menuStep {
	return menuStep{wait: at, before: func() { time.Sleep(50 * time.Millisecond); syscall.Kill(r.pid(), sent) }}
}

// slowKeychain makes the Keychain wait before one kind of request, as it does while it asks to be unlocked.
func (r ownTerminalRun) slowKeychain(request, seconds string) {
	r.t.Helper()
	real := r.store.SecurityBin + "-real"
	if err := os.Rename(r.store.SecurityBin, real); err != nil {
		r.t.Fatal(err)
	}
	script := "#!/bin/zsh -f\n[[ $1 != " + request + "* ]] || { : > " + filepath.Join(r.folder, "waiting") + "; sleep " + seconds + "; }\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(r.store.SecurityBin, []byte(script), 0o755); err != nil {
		r.t.Fatal(err)
	}
}

func (r ownTerminalRun) keychainWaits() {
	for range 1000 {
		if _, err := os.Stat(filepath.Join(r.folder, "waiting")); err == nil {
			time.Sleep(50 * time.Millisecond)
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.t.Error("the Keychain was not asked")
}

var toKeep = []menuStep{{wait: atMenu, input: "\r"}, {wait: atValue, input: pastedKey + "\r"}}

func then(steps []menuStep, more ...menuStep) []menuStep { return append(slices.Clone(steps), more...) }

func TestTheOwnTerminalComesBackAfterASignal(t *testing.T) {
	for place, before := range map[string][]menuStep{atMenu: nil, atValue: toKeep[:1], atKeep: toKeep} {
		for sent, exit := range map[syscall.Signal]string{syscall.SIGINT: "exit 130", syscall.SIGTERM: "exit 143", syscall.SIGHUP: "exit 129", syscall.SIGQUIT: "exit 131"} {
			t.Run(strings.TrimSpace(place)+", "+sent.String(), func(t *testing.T) {
				t.Parallel()
				r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
				screen, _ := driveMenu(t, r.cmd, then(before, r.sends(place, sent))...)
				r.clean(screen)
				if !strings.Contains(plainMarks(screen), "\n  ✗ Something stopped envctl. Nothing was saved.\n"+exit+"\n") || strings.Contains(screen, "goroutine") {
					t.Errorf("want %s:\n%s", exit, screen)
				}
				if strings.Count(screen, marksOn) != strings.Count(screen, marksOff) {
					t.Errorf("the terminal goes on marking pastes:\n%q", screen)
				}
				r.wantSaved("NEW_KEY", "", "")
			})
		}
	}
}

// The rest of a paste can come late, and none of it may reach the shell.
func TestTheEndOfAPasteAtSetDoesNotReachTheShell(t *testing.T) {
	late := []menuStep{after(120*time.Millisecond, "ky-late"), after(120*time.Millisecond, "ky-later\r"), after(120*time.Millisecond, "ky-last\r")}
	for label, steps := range map[string][]menuStep{
		"refused": {{wait: atMenu, input: "\r"}, {wait: atValue, input: "ky-a\tky-b\rky-c"}},
		"saved":   then(toKeep, menuStep{wait: atKeep, input: "\r"}),
		"cancel":  {{wait: atMenu, input: "\r"}, {wait: atValue, input: "ky-a\x03ky-b"}},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			screen, _ := driveMenu(t, r.cmd, append(steps, late...)...)
			r.clean(screen)
		})
	}
}

// The terminal marks where a paste ends. Whatever ends set in the middle of one, the rest is dropped to that mark, and a
// pause is not taken for the end.
func TestAMarkedPasteIsDroppedToItsEnd(t *testing.T) {
	late := func(input string) menuStep { return after(600*time.Millisecond, input) }
	rest := []menuStep{late("ky-two\r"), late("ky-three"), late("ky-four"), late("ky-five\r\x1b[201~")}
	begin := menuStep{input: "\x1b[200~ky-one"}
	for place, before := range map[string][]menuStep{atMenu: nil, atValue: toKeep[:1], atKeep: toKeep} {
		for end, tc := range map[string]struct {
			limit string
			steps func(ownTerminalRun) []menuStep
		}{
			"a signal": {"", func(r ownTerminalRun) []menuStep {
				return append([]menuStep{{wait: place, input: begin.input}, r.sends("", syscall.SIGTERM)}, rest...)
			}},
			"time": {"ENVCTL_TEST_WINDOW_LIMIT=1500ms", func(ownTerminalRun) []menuStep {
				return append([]menuStep{{wait: place}, after(700*time.Millisecond, begin.input)}, rest...)
			}},
		} {
			t.Run(strings.TrimSpace(place)+", "+end, func(t *testing.T) {
				t.Parallel()
				r := newOwnTerminal(t, "set NEW_KEY", aroundWindow, tc.limit)
				screen, _ := driveMenu(t, r.cmd, then(before, tc.steps(r)...)...)
				r.clean(screen)
				if strings.Contains(screen, "exit 0") {
					t.Errorf("set went on:\n%s", screen)
				}
			})
		}
	}
	for label, tc := range map[string]struct{ stop, exit string }{"refused": {"\t", "Copy only the key, then try again.\nexit 1"}, "cancelled": {"\x03", "Nothing was saved.\nexit 130"}} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			screen, _ := driveMenu(t, r.cmd, then(toKeep[:1], menuStep{wait: atValue, input: begin.input + tc.stop}, after(1600*time.Millisecond, "ky-two\r"), late("ky-three\r\x1b[201~"))...)
			r.clean(screen)
			if !strings.Contains(plainMarks(screen), tc.exit+"\n") {
				t.Errorf("screen\n%s", screen)
			}
		})
	}
	for place, before := range map[string][]menuStep{atMenu: nil, atValue: toKeep[:1], atKeep: toKeep} {
		for _, cut := range []int{1, 2, 3, 5} {
			t.Run(fmt.Sprintf("%s, its opening mark cut after %d", strings.TrimSpace(place), cut), func(t *testing.T) {
				t.Parallel()
				r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
				screen, _ := driveMenu(t, r.cmd, then(before, menuStep{wait: place, input: begin.input[:cut]}, after(200*time.Millisecond, begin.input[cut:]), rest[0], rest[1], rest[2], rest[3], late("\x03"))...)
				r.clean(screen)
				r.wantSaved("NEW_KEY", "", "")
			})
		}
	}
}

// A paste can come right behind an Enter, before envctl has written its next line.
func TestAMarkedPasteRightBehindEnter(t *testing.T) {
	late := func(input string) menuStep { return after(600*time.Millisecond, input) }
	rest := []menuStep{late("\rky-two\r"), late("ky-three\r"), late("ky-four\r"), late("ky-five\r\x1b[201~")}
	behind := []menuStep{toKeep[0], {wait: atValue, input: pastedKey + "\r\x1b[200~ky-one"}}
	for label, tc := range map[string]struct {
		limit string
		steps func(ownTerminalRun) []menuStep
	}{
		"a signal": {"", func(r ownTerminalRun) []menuStep {
			return append([]menuStep{after(300*time.Millisecond, ""), r.sends("", syscall.SIGTERM)}, rest...)
		}},
		"time":   {"ENVCTL_TEST_WINDOW_LIMIT=1200ms", func(ownTerminalRun) []menuStep { return rest }},
		"Ctrl-C": {"", func(ownTerminalRun) []menuStep { return then(rest, menuStep{wait: atKeep, input: "\x03"}) }},
	} {
		t.Run("the value's, "+label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow, tc.limit)
			screen, _ := driveMenu(t, r.cmd, then(behind, tc.steps(r)...)...)
			r.clean(screen)
			r.wantSaved("NEW_KEY", "", "") // an Enter inside the paste is no answer
		})
	}
	for label, begin := range map[string][]menuStep{
		"":                          {{wait: atKeep, input: "\r\x1b[200~ky-one"}},
		", its mark cut":            {{wait: atKeep, input: "\r"}, after(200*time.Millisecond, "\x1b[20"), after(200*time.Millisecond, "0~ky-one")},
		", its mark cut for longer": {{wait: atKeep, input: "\r\x1b[200"}, after(600*time.Millisecond, "~ky-one")},
	} {
		t.Run("the last one, while the Keychain waits"+label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			if label != ", its mark cut for longer" { // that one goes on after the save
				r.slowKeychain("-i", "1.5")
			}
			screen, _ := driveMenu(t, r.cmd, append(then(toKeep, begin...), rest...)...)
			r.clean(screen)
			if strings.LastIndex(screen, marksOff) < strings.Index(screen, "Saved NEW_KEY") {
				t.Errorf("the terminal stops marking a paste before the outcome:\n%q", screen)
			}
			r.wantSaved("NEW_KEY", pastedKey, store.Hidden)
		})
	}
}

// A paste without marks is dropped for as long as it goes on. After a signal there are two more seconds for it, from the
// signal on.
func TestALongPasteIsDroppedToItsEnd(t *testing.T) {
	parts := func(n int) (steps []menuStep) {
		for range n {
			steps = append(steps, after(100*time.Millisecond, "ky-more\r"))
		}
		return steps
	}
	for label, tc := range map[string]struct {
		stop, exit string
		sent       syscall.Signal
	}{"cancelled": {"\x03", "exit 130", 0}, "refused": {"\t", "exit 1\n", 0}, "refused, then a signal": {"\t", "exit 143", syscall.SIGTERM}} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			steps := append(then(toKeep[:1], menuStep{wait: atValue, input: "ky-one" + tc.stop}), parts(28)...)
			if tc.sent != 0 {
				steps = append(steps, r.sends("", tc.sent))
			}
			screen, _ := driveMenu(t, r.cmd, append(steps, parts(8)...)...)
			r.clean(screen)
			if !strings.Contains(screen, tc.exit) {
				t.Errorf("want %s:\n%s", tc.exit, screen)
			}
		})
	}
}

func TestACancelWhereCtrlCIsIgnored(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", "trap '' INT; "+strings.TrimPrefix(aroundWindow, "trap : INT QUIT; "))
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: atMenu, input: "\x03"})
	r.clean(screen)
	if !strings.Contains(screen, "exit 130\n") {
		t.Errorf("screen\n%s", screen)
	}
}

// A pause of up to two seconds is a slow connection's, so the paste's own line break is no answer. After a longer one it
// can be the user's, and the rest still goes nowhere.
func TestALineBreakAfterAPauseInAPaste(t *testing.T) {
	late := func(input string) menuStep { return after(600*time.Millisecond, input) }
	rest := []menuStep{late("ky-two\r"), late("ky-three\r"), late("ky-four\r\x1b[201~")}
	const begin = "\x1b[200~ky-one"
	for label, before := range map[string][]menuStep{
		"the menu":         {{wait: atMenu, input: begin}},
		"behind the value": {toKeep[0], {wait: atValue, input: pastedKey + "\r" + begin}},
		"the question":     then(toKeep, menuStep{wait: atKeep, input: begin}),
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			screen, _ := driveMenu(t, r.cmd, append(then(before, after(1300*time.Millisecond, "\r")), append(rest, late("\x03"))...)...)
			r.clean(screen)
			if label == "the menu" && strings.Contains(screen, atValue) {
				t.Errorf("the paste answered the menu:\n%s", screen)
			}
			r.wantSaved("NEW_KEY", "", "")
		})
	}
	t.Run("the question, after a longer pause", func(t *testing.T) {
		t.Parallel()
		r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
		screen, _ := driveMenu(t, r.cmd, append(then(toKeep, menuStep{wait: atKeep, input: begin}, after(2400*time.Millisecond, "\r")), rest...)...)
		r.clean(screen)
		r.wantSaved("NEW_KEY", pastedKey, store.Hidden)
	})
	t.Run("the questions die", func(t *testing.T) {
		t.Parallel()
		r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
		screen, _ := driveMenu(t, r.cmd, append(then(toKeep, menuStep{wait: atKeep, input: begin}, menuStep{before: func() {
			time.Sleep(100 * time.Millisecond)
			if err := exec.Command("/usr/bin/pkill", "-KILL", "-P", strconv.Itoa(r.pid())).Run(); err != nil {
				t.Error(err)
			}
		}}), rest...)...)
		r.clean(screen)
	})
}

// The terminal is given back a moment after the outcome. Signals count until then.
func TestASignalWhileTheTerminalIsGivenBack(t *testing.T) {
	onAMac(t)
	for label, tc := range map[string]struct {
		sent syscall.Signal
		exit string
		come bool
	}{"Ctrl-C": {syscall.SIGINT, "exit 130", false}, "TERM": {syscall.SIGTERM, "exit 143", true}, `Ctrl-\`: {syscall.SIGQUIT, "exit 131", false}} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY --scope command", "print '[go]'; sleep 0.3; "+aroundWindow)
			steps := []menuStep{{wait: "[go]", input: "echo one\n"}, {wait: atValue, input: pastedKey + "\r"}, {wait: atKeep, input: "\r"}, r.sends("Saved", tc.sent)}
			screen, _ := driveMenu(t, r.cmd, steps...)
			if !strings.Contains(screen, tc.exit) || strings.Contains(screen, "goroutine") || strings.Contains(screen, "next line: echo") != tc.come {
				t.Errorf("want %s:\n%s", tc.exit, screen)
			}
		})
	}
	t.Run("while a key repeats", func(t *testing.T) {
		t.Parallel()
		r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
		var sent time.Time
		steps := then(toKeep, menuStep{wait: atKeep, input: "\r"}, menuStep{wait: "Saved", input: "x"})
		for n := range 60 {
			if n == 10 {
				steps = append(steps, r.sends("", syscall.SIGTERM), menuStep{before: func() { sent = time.Now() }})
			}
			steps = append(steps, after(100*time.Millisecond, "x"))
		}
		var took time.Duration
		done := make(chan struct{})
		go func() {
			defer close(done)
			for range 1000 {
				time.Sleep(10 * time.Millisecond)
				if pid := r.pidNow(); pid > 0 && syscall.Kill(pid, 0) != nil {
					took = time.Since(sent)
					return
				}
			}
		}()
		driveMenu(t, r.cmd, steps...)
		<-done
		if took <= 0 || took > 3*time.Second {
			t.Errorf("envctl ended %v after the signal", took)
		}
	})
}

// Lines pasted together with set reach the terminal before it runs. They are commands, and never the key.
func TestCommandsPastedWithSetRunAfterwards(t *testing.T) {
	onAMac(t)
	const waiting = "envctl set B\nenvctl list; echo \t'ü'\npart"
	come := regexp.MustCompile(`(?s)next line: envctl\\ set\\ B\n.*next line: envctl\\ list.*next line: part\n`)
	value := func(input string) menuStep { return menuStep{wait: atValue, input: input} }
	kept := menuStep{wait: atKeep, input: "\r"}
	for label, tc := range map[string]struct {
		args, saved, env string
		steps            []menuStep
		come             bool
		sent             syscall.Signal
	}{
		"saved":                        {"set NEW_KEY", pastedKey, "", then(toKeep, kept), true, 0},
		"saved, straight to the value": {"set NEW_KEY --scope command", pastedKey, "", []menuStep{value(pastedKey + "\r"), kept}, true, 0},
		"refused":                      {"set NEW_KEY --scope command", "", "", []menuStep{value("ky-\t")}, true, 0},
		"out of time":                  {"set NEW_KEY --scope command", "", "ENVCTL_TEST_WINDOW_LIMIT=500ms", []menuStep{value("ky-")}, true, 0},
		"cancelled":                    {"set NEW_KEY --scope command", "", "", []menuStep{value("ky-\x03")}, false, 0},
		"stopped":                      {"set NEW_KEY --scope command", "", "", []menuStep{value("ky-")}, true, syscall.SIGTERM},
		"stopped by Ctrl-C's signal":   {"set NEW_KEY --scope command", "", "", []menuStep{value("ky-")}, false, syscall.SIGINT},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, tc.args, "print '[go]'; sleep 0.3; "+aroundWindow, tc.env)
			steps := append([]menuStep{{wait: "[go]", input: waiting}}, tc.steps...)
			if tc.sent != 0 {
				steps = append(steps, r.sends("", tc.sent))
			}
			if tc.come {
				steps = append(steps, menuStep{wait: "[ready]", input: "\n"})
			}
			screen, _ := driveMenu(t, r.cmd, steps...)
			if come.MatchString(screen) != tc.come || !tc.come && strings.Contains(screen, "next line:") || strings.Contains(screen, "ky-") {
				t.Errorf("the commands that waited:\n%s", screen)
			}
			r.restored(screen)
			scope := store.Hidden
			if tc.saved == "" {
				scope = ""
			}
			r.wantSaved("NEW_KEY", tc.saved, scope)
		})
	}
}

// zsh takes a marked paste whole and holds its later lines itself. It drops them when Ctrl-C ends a command, and only then.
func TestACancelStopsAPastedList(t *testing.T) {
	typed := func(input string) menuStep { return after(300*time.Millisecond, input) }
	value := []menuStep{{wait: atMenu, input: "\r"}}
	for label, tc := range map[string]struct {
		steps []menuStep
		goes  bool
	}{
		"Ctrl-C at the menu":     {[]menuStep{{wait: atMenu, input: "\x03"}}, false},
		"Escape at the menu":     {[]menuStep{{wait: atMenu, input: "\x1b"}}, false},
		"Ctrl-D at the value":    {then(value, menuStep{wait: atValue, input: "ky-\x04"}), false},
		"Ctrl-C at the question": {then(toKeep, menuStep{wait: atKeep, input: "\x03"}), false},
		"refused":                {then(value, menuStep{wait: atValue, input: "ky-\t"}), true},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", interactive)
			steps := append([]menuStep{typed("\x1b[200~$ENVCTL\necho af''ter\x1b[201~"), typed("\r")}, tc.steps...)
			screen, _ := driveMenu(t, r.cmd, then(steps, menuStep{wait: "Nothing was saved."}, after(700*time.Millisecond, "echo status $?\n"), typed("exit\n"))...)
			screen = plainMarks(screen)
			if strings.Contains(screen, "\nafter\n") != tc.goes || strings.Contains(screen, "\nstatus 130\n") == tc.goes {
				t.Errorf("the rest of the list ran: want %v\n%s", tc.goes, screen)
			}
		})
	}
}

// A terminal cannot take back more than about 1,000 characters. Then nothing is taken, and a window asks.
func TestALongListOfCommandsStaysWhole(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", "print '[go]'; sleep 0.3; "+aroundWindow)
	var list strings.Builder
	for n := range 60 {
		fmt.Fprintf(&list, "echo line-%02d %s\n", n, strings.Repeat("x", 30))
	}
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: "[go]", input: list.String()}, r.opened(""), r.answer(saveAnswer))
	for n := range 60 {
		if !strings.Contains(screen, fmt.Sprintf("next line: echo\\ line-%02d\\ %s\n", n, strings.Repeat("x", 30))) {
			t.Fatalf("line %d is lost or changed:\n%s", n, screen)
		}
	}
	r.restored(screen)
	r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
}

func TestCtrlZDoesNothingWhileSetAsks(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: atMenu, input: "\x1a"}, after(150*time.Millisecond, "\r"), menuStep{wait: atValue, input: "ky-"}, after(150*time.Millisecond, "\x1a"),
		after(150*time.Millisecond, "one\r"), menuStep{wait: atKeep, input: "\x1a"}, after(150*time.Millisecond, "\r"))
	r.clean(screen)
	if strings.Contains(screen, "First choose") {
		t.Errorf("Ctrl-Z counts as a paste:\n%s", screen)
	}
	r.wantSaved("NEW_KEY", "ky-one", store.Hidden)
	t.Run("in a paste", func(t *testing.T) {
		r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
		screen, _ := driveMenu(t, r.cmd, menuStep{wait: atMenu, input: "\r"}, menuStep{wait: atValue, input: "ky-\x1aone\r"})
		r.clean(screen)
		r.wantSaved("NEW_KEY", "", "")
	})
}

// Another program can stop envctl. The shell then has its terminal, and after fg typing is hidden again.
func TestAStopFromOutsideWhileSetAsks(t *testing.T) {
	onAMac(t)
	typed := func(input string) menuStep { return after(300*time.Millisecond, input) }
	start := []menuStep{typed("$ENVCTL\n"), {wait: atMenu, input: "\r"}}
	t.Run("fg", func(t *testing.T) {
		t.Parallel()
		r := newOwnTerminal(t, "set NEW_KEY", interactive)
		screen, _ := driveMenu(t, r.cmd, then(start, r.sends(atValue, syscall.SIGSTOP), menuStep{wait: "suspended"}, typed("stty -a | grep -oE ' -?echo '; echo hel''lo\n"), menuStep{wait: "\nhello"},
			typed("fg\n"), menuStep{wait: "continued"}, typed(pastedKey+"\r"), menuStep{wait: atKeep, input: "\r"}, menuStep{wait: "Saved"}, typed("exit\n"))...)
		if strings.Contains(screen, "synthetic") || !strings.Contains(screen, " echo ") {
			t.Errorf("a stop shows the key, or leaves typing hidden:\n%q", screen)
		}
		r.wantSaved("NEW_KEY", pastedKey, store.Hidden)
	})
	for label, tc := range map[string]struct {
		request string
		steps   []menuStep
	}{"before the first question": {"find-generic", nil}, "while it saves": {"-i", then(toKeep, menuStep{wait: atKeep, input: "\r"})}} {
		t.Run("fg, "+label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", interactive)
			r.slowKeychain(tc.request, "8")
			steps := then([]menuStep{typed("$ENVCTL\n")}, tc.steps...)
			screen, _ := driveMenu(t, r.cmd, then(steps, menuStep{before: r.keychainWaits}, r.sends("", syscall.SIGSTOP), menuStep{wait: "suspended"}, typed("fg\n"), menuStep{wait: "continued"}, typed("ky-second"), typed("\x03"), typed("exit\n"))...)
			if strings.Contains(screen, "ky-second") {
				t.Errorf("what is typed after fg shows:\n%q", screen)
			}
		})
	}
	t.Run("ended while stopped", func(t *testing.T) {
		t.Parallel()
		r := newOwnTerminal(t, "set NEW_KEY", interactive)
		screen, _ := driveMenu(t, r.cmd, then(start, r.sends(atValue, syscall.SIGSTOP), menuStep{wait: "suspended"}, typed("kill %1\n"), typed("\n"), menuStep{wait: "terminated"}, typed("exit\n"))...)
		if left, _ := os.ReadDir(filepath.Join(r.folder, "tmp")); len(left) > 0 {
			t.Errorf("%s stays behind:\n%s", left[0].Name(), screen)
		}
	})
}

// The Keychain can wait for its password. Ctrl-C works then, and typing stays hidden.
func TestTheOwnTerminalWhileTheKeychainWaits(t *testing.T) {
	for label, tc := range map[string]struct {
		request string
		steps   []menuStep
	}{"before the question": {"find-generic", nil}, "while it saves": {"-i", then(toKeep, menuStep{wait: atKeep, input: "\r"})}} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			r.slowKeychain(tc.request, "8")
			began := time.Now()
			screen, _ := driveMenu(t, r.cmd, append(tc.steps, menuStep{before: r.keychainWaits, input: pastedKey}, after(100*time.Millisecond, "\x1a"), after(100*time.Millisecond, "\x03"))...)
			r.clean(screen)
			if took := time.Since(began); took > 6*time.Second || !strings.Contains(screen, "exit 130\n") {
				t.Errorf("after %v:\n%s", took, screen)
			}
			if strings.Contains(screen, "✗") || strings.Contains(screen, "Saved") {
				t.Errorf("envctl cannot know whether the key was saved:\n%s", screen)
			}
		})
		t.Run(label+", behind a long paste", func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
			r.slowKeychain(tc.request, "8")
			began := time.Now()
			screen, _ := driveMenu(t, r.cmd, then(tc.steps, menuStep{before: r.keychainWaits, input: strings.Repeat(pastedKey, 120)}, after(200*time.Millisecond, "\x03"))...)
			r.clean(screen)
			if took := time.Since(began); took > 6*time.Second || !strings.Contains(screen, "exit 130\n") {
				t.Errorf("after %v:\n%s", took, screen)
			}
		})
	}
}

// Ctrl-C reaches the Keychain's program too. A stop for envctl alone does not wait for that program.
func TestAStopForEnvctlAloneWhileTheKeychainWaits(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
	r.slowKeychain("-i", "8")
	var asked time.Time
	screen, _ := driveMenu(t, r.cmd, then(toKeep, menuStep{wait: atKeep, input: "\r"}, menuStep{before: r.keychainWaits}, r.sends("", syscall.SIGTERM), menuStep{before: func() { asked = time.Now() }},
		menuStep{wait: "[ready]", before: func() {
			if took := time.Since(asked); took > 3*time.Second {
				t.Errorf("envctl ended after %v", took)
			}
		}})...)
	r.clean(screen)
	if !strings.Contains(screen, "exit 143\n") {
		t.Errorf("screen\n%s", screen)
	}
}

func TestQuestionsThatDieHalfway(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
	screen, _ := driveMenu(t, r.cmd, then(toKeep[:1], menuStep{wait: atValue, input: "ky-"}, after(100*time.Millisecond, ""), menuStep{before: func() {
		if err := exec.Command("/usr/bin/pkill", "-KILL", "-P", strconv.Itoa(r.pid())).Run(); err != nil {
			t.Error(err)
		}
	}})...)
	r.clean(screen)
	if !strings.HasSuffix(strings.Split(plainMarks(screen), "\nexit 1\n")[0], "•••\n  ✗ envctl could not finish asking for NEW_KEY, so nothing was saved. Try again.") {
		t.Errorf("screen\n%q", screen)
	}
	r.wantSaved("NEW_KEY", "", "")
}

// A script that cannot keep the limit does not keep the terminal.
func TestTheLimitHoldsForAStoppedScript(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", aroundWindow, "ENVCTL_TEST_WINDOW_LIMIT=1s")
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: atMenu, before: func() {
		if err := exec.Command("/usr/bin/pkill", "-STOP", "-P", strconv.Itoa(r.pid())).Run(); err != nil {
			t.Error(err)
		}
	}})
	r.clean(screen)
	if !strings.Contains(plainMarks(screen), "✗ Time ran out. Nothing was saved.\nexit 1\n") {
		t.Errorf("screen\n%s", screen)
	}
}

// What comes right behind the name on the home page is no command for the shell, however long it is.
func TestAKeyRightBehindTheNameGoesNowhere(t *testing.T) {
	for label, key := range map[string]string{"short": pastedKey, "long": strings.Repeat(pastedKey, 45)} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "", aroundWindow, "ENVCTL_TEST_HIDDEN=named", "ENVCTL_TEST_WINDOW=", "ENVCTL_TERMINAL=none")
			// The terminal itself shows it here, because it has to wait there before set begins.
			screen, _ := driveMenu(t, r.cmd, menuStep{wait: "[named]", input: key + "\r"}, menuStep{wait: atMenu}, after(400*time.Millisecond, "\x03"))
			if strings.Contains(screen, "next line:") || strings.Contains(screen, "new window") || !strings.Contains(screen, "exit 130\n") {
				t.Errorf("what followed the name went on:\n%s", screen)
			}
			r.restored(screen)
		})
	}
}

func TestSetInTheBackgroundOpensAWindow(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", interactive)
	screen, _ := driveMenu(t, r.cmd, after(300*time.Millisecond, "$ENVCTL &\n"), r.opened("echo hel''lo\n"), menuStep{wait: "hello"}, r.answer(saveAnswer), menuStep{wait: "Saved"}, after(300*time.Millisecond, "exit\n"))
	if strings.Contains(screen, "tty output") || strings.Contains(screen, "tty input") {
		t.Errorf("the shell stopped envctl:\n%s", screen)
	}
	r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
}

// A forced kill leaves nobody to put the terminal right, but the questions must not go on reading what the user types.
func TestTheQuestionsEndWithEnvctl(t *testing.T) {
	onAMac(t)
	r := newOwnTerminal(t, "set NEW_KEY", interactive)
	screen, _ := driveMenu(t, r.cmd, after(300*time.Millisecond, "$ENVCTL\n"), menuStep{wait: atMenu, input: "\r"}, r.sends(atValue, syscall.SIGKILL), menuStep{wait: "killed"},
		after(300*time.Millisecond, "echo hel''lo; ps -axo command | grep -c \"$TMPDIR/envctl-entry-[^\\\"]*command\" | sed 's/^/left /'\n"), menuStep{wait: "left "}, after(100*time.Millisecond, "exit\n"))
	if !strings.Contains(screen, "\nhello\n") || !strings.Contains(screen, "left 0\n") {
		t.Errorf("the questions go on:\n%s", screen)
	}
}

// While the question waits, the value is only in memory.
func TestAKeyTypedAtSetTouchesNoFileAndNoArgument(t *testing.T) {
	r := newOwnTerminal(t, "set NEW_KEY", aroundWindow)
	seen := 0
	look := func() {
		filepath.WalkDir(r.folder, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && entry.Type().IsRegular() {
				seen++
				if data, _ := os.ReadFile(path); bytes.Contains(data, []byte(pastedKey)) {
					t.Errorf("%s holds the key", path)
				}
			}
			return nil
		})
		if running, err := exec.Command("/bin/ps", "axeww").Output(); err != nil || bytes.Contains(running, []byte(pastedKey)) {
			t.Errorf("a running program's arguments or environment hold the key, or ps failed: %v", err)
		}
	}
	screen, _ := driveMenu(t, r.cmd, then(toKeep, menuStep{wait: atKeep, before: look, input: "\r"}, menuStep{wait: "Saved", before: look})...)
	r.clean(screen)
	if seen < 2 {
		t.Errorf("looked at %d files, not at the script", seen)
	}
}

// envctl asks the terminal for its background once, and what is typed meanwhile is no answer to a question.
func TestTheColourQuestionAtSet(t *testing.T) {
	onAMac(t)
	for label, tc := range map[string]struct{ answer, late, title, heading string }{
		"white":                 {saysWhite + saysKind, "", darkTitle, "\x1b[38;5;25m◇"},
		"dark":                  {saysDark + saysKind, "", paleTitle, "\x1b[38;5;153m◇"},
		"typed with the answer": {pastedKey + saysWhite + saysKind + "\r", "", darkTitle, "First choose"},
		"Enter with the answer": {"\r" + saysWhite + saysKind, "", darkTitle, "First choose"},
		"late, at the menu":     {"", saysWhite + saysKind, basicTitle, "\x1b[34m◇"},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newOwnTerminal(t, "set NEW_KEY", "unset NO_COLOR; TERM=xterm-256color; "+aroundWindow)
			screen, _ := driveMenu(t, r.cmd, menuStep{wait: backgroundQuestion, input: tc.answer}, menuStep{wait: atMenu}, after(150*time.Millisecond, tc.late), after(300*time.Millisecond, "\r"),
				menuStep{wait: "  Value     ", input: pastedKey + "\r"}, menuStep{wait: atKeep, input: "\r"})
			r.clean(screen)
			if strings.Count(screen, backgroundQuestion) != 1 || !strings.Contains(screen, tc.title) || !strings.Contains(screen, tc.heading) || strings.Contains(screen, "rgb:") || strings.Contains(screen, "?1;2") {
				t.Errorf("the colours or the answer are wrong:\n%q", screen)
			}
			r.wantSaved("NEW_KEY", pastedKey, store.Hidden)
		})
	}
}

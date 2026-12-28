package startup

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/rcverse/envctl/internal/render"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Move asks for one key's old lines to go. Shell means the loading line will deliver the key.
type Move struct {
	Key   *Key
	Shell bool
}

// Kept is a key whose old lines stay, and why.
type Kept struct {
	Key    *Key
	Reason string
	Places []Place // where the key still is, when that is not all its places
}

// Change is one file's new text. Names lists the keys whose lines change in it.
type Change struct {
	File    *File
	Names   []string
	AddHook bool

	replace map[int]string // by line number
}

// PlanRemoval works out which lines can go. ~/.zshrc comes first, so the loading line is in place
// before a Shell key's line leaves any other file.
func (s *Scan) PlanRemoval(moves []Move, envctlOnPath bool) ([]Change, []Kept, error) {
	var kept []Kept
	changes := map[*File]*Change{}
	why := s.hookProblem(envctlOnPath)
	addHook := false
	for _, move := range moves {
		key := move.Key
		reason := ""
		for _, place := range key.Places {
			if place.File.ReadOnly != "" {
				reason = "envctl does not change " + render.Whole(place.File.Shown) + ", because " + place.File.ReadOnly + "."
			}
		}
		if reason == "" && move.Shell {
			reason = why
		}
		if reason == "" {
			if at, used := s.usedTooEarly(key, move.Shell); used {
				reason = "A startup file uses it at " + at.whole() + ", before envctl would load it."
				if !move.Shell {
					reason = "A startup file uses it at " + at.whole() + "."
				}
			}
		}
		if reason != "" {
			kept = append(kept, Kept{Key: key, Reason: reason})
			continue
		}
		addHook = addHook || move.Shell && s.hook == 0
		for _, place := range key.Places {
			a, _ := movable(place.File.lines[place.Line-1])
			change(changes, place.File).set(place.Line, key.Name, note(a.indent, key.Name, a.comment))
		}
	}
	if addHook {
		change(changes, s.zshrc).AddHook = true
	}
	if s.zsh.err != nil {
		return nil, nil, s.zsh.err
	}
	return s.ordered(changes), kept, nil
}

func change(changes map[*File]*Change, f *File) *Change {
	if changes[f] == nil {
		changes[f] = &Change{File: f, replace: map[int]string{}}
	}
	return changes[f]
}

func (c *Change) set(line int, name, text string) {
	c.replace[line] = text
	if !slices.Contains(c.Names, name) {
		c.Names = append(c.Names, name)
	}
}

func (s *Scan) ordered(changes map[*File]*Change) []Change {
	var out []Change
	for _, f := range append([]*File{s.zshrc}, s.files...) {
		if c := changes[f]; c != nil {
			out = append(out, *c)
			delete(changes, f)
		}
	}
	return out
}

// hookProblem says why Shell keys could not load from envctl, or nothing when they can.
func (s *Scan) hookProblem(envctlOnPath bool) string {
	add := " Add " + Hook + " to ~/.zshrc yourself, then run this again."
	switch {
	case !envctlOnPath:
		return "Your shell can't find envctl, so new terminals could not load the key."
	case s.zshrc == nil:
		return "envctl could not read ~/.zshrc, so it can't tell whether new terminals would load the key."
	case s.hook > 0:
		return ""
	case s.zshrc.ReadOnly != "":
		return "~/.zshrc does not load envctl's keys, and envctl does not change it, because " + s.zshrc.ReadOnly + "." + add
	case s.shellStops() < len(s.zshrc.lines):
		return fmt.Sprintf("~/.zshrc can stop at line %d, before a loading line at the end would run. Add %s above that line yourself, then run this again.", s.shellStops()+1, Hook)
	case len(s.zshrc.lines) > 0 && !s.zshrc.complete(len(s.zshrc.lines)):
		return "~/.zshrc does not end cleanly, so envctl can't add its loading line." + add
	}
	return ""
}

// usedTooEarly finds a line that uses the key before envctl would deliver it. A line inside a
// function counts too, because envctl can't tell when it runs.
func (s *Scan) usedTooEarly(key *Key, shell bool) (Place, bool) {
	for _, f := range s.files {
		for i, line := range f.lines {
			place := Place{File: f, Line: i + 1}
			if reads, changes := uses(line, key.Name); !reads && !changes || slices.Contains(key.Places, place) {
				continue
			}
			position := f.rootLine
			if position == 0 {
				position = i + 1
			}
			loaded := !f.elsewhere && s.hook > 0 && position > s.hook
			if !shell || !loaded {
				return place, true
			}
		}
	}
	return Place{}, false
}

// Restore is one note to turn back into a line, with the value envctl holds.
type Restore struct {
	Note  Note
	Value string
}

// PlanRestore turns notes back into export lines.
func (s *Scan) PlanRestore(restores []Restore) []Change {
	changes := map[*File]*Change{}
	for _, r := range restores {
		f := r.Note.Place.File
		m := noteLine.FindStringSubmatch(f.lines[r.Note.Place.Line-1])
		line := m[1] + "export " + r.Note.Name + "=" + quote(r.Value)
		if m[3] != "" {
			line += " " + m[3]
		}
		change(changes, f).set(r.Note.Place.Line, r.Note.Name, line)
	}
	return s.ordered(changes)
}

// SetAt reports a line that may set the name, so undo does not add a second one.
func (s *Scan) SetAt(name string) (Place, bool) {
	return s.mayChange(name, func(Place) bool { return false })
}

func quote(value string) string { return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'" }

var (
	ErrChanged = errors.New("it changed while envctl was running")
	errParse   = errors.New("the result would not be valid zsh")
)

func (c Change) text() []byte {
	var b bytes.Buffer
	for i, line := range c.File.lines {
		if text, ok := c.replace[i+1]; ok {
			line = text
		}
		b.WriteString(line)
		b.WriteString(c.File.ends[i])
	}
	if c.AddHook {
		if n := len(c.File.ends); n > 0 && c.File.ends[n-1] == "" {
			b.WriteByte('\n')
		}
		b.WriteString("\n# Load envctl's Shell keys.\n" + Hook + "\n")
	}
	return b.Bytes()
}

// Apply replaces the file in one step, or leaves it exactly as it was.
func (c Change) Apply() error {
	text := c.text()
	zsh := c.File.zsh
	if zsh.parses(string(c.File.data)) && !zsh.parses(string(text)) {
		return errors.Join(zsh.err, errParse)
	}
	if zsh.err != nil {
		return zsh.err
	}
	if err := replaceFile(c.File, text); err != nil {
		return err
	}
	c.File.setData(text)
	c.File.Exists = true
	return nil
}

// beforeSwap runs between the last check and the swap, for tests.
var beforeSwap = func() {}

func replaceFile(f *File, text []byte) (result error) {
	dir, err := os.MkdirTemp(filepath.Dir(f.Path), ".envctl-")
	if err != nil {
		return errors.New("envctl could not write in its folder")
	}
	working := filepath.Join(dir, "file")
	defer func() {
		if err := discard(dir, working); err != nil && result == nil {
			result = fmt.Errorf("it was changed, but envctl could not remove its working folder %s", dir)
		}
	}()
	flags := os.O_WRONLY | os.O_TRUNC
	if f.Exists {
		// cp -p keeps the mode, access rules and attributes the user gave the file.
		if err := exec.Command("/bin/cp", "-p", f.Path, working).Run(); err != nil {
			return errors.New("envctl could not make a working copy")
		}
	} else {
		flags |= os.O_CREATE
	}
	file, err := os.OpenFile(working, flags, 0o644)
	if err != nil {
		return errors.New("envctl could not write the working copy")
	}
	_, err = file.Write(text)
	err = errors.Join(err, file.Sync(), file.Close())
	if err != nil {
		return errors.New("envctl could not finish the working copy")
	}
	if !unchanged(f) {
		return ErrChanged
	}
	beforeSwap()
	if err := os.Rename(working, f.Path); err != nil {
		return errors.New("envctl could not replace it")
	}
	if parent, err := os.Open(filepath.Dir(f.Path)); err == nil {
		parent.Sync()
		parent.Close()
	}
	return nil
}

func unchanged(f *File) bool {
	if !f.Exists {
		_, err := os.Lstat(f.Path)
		return errors.Is(err, fs.ErrNotExist)
	}
	if resolved(f.named) != f.Path {
		return false
	}
	now, err := os.ReadFile(f.Path)
	return err == nil && bytes.Equal(now, f.data)
}

// discard removes the working folder. A copy inherits the original's flags and access rules, and
// those can forbid deletion, so they are cleared on a second try.
func discard(dir, working string) error {
	if os.RemoveAll(dir) == nil {
		return nil
	}
	exec.Command("/usr/bin/chflags", "-R", "0", dir).Run()
	exec.Command("/bin/chmod", "-RN", dir).Run()
	os.Truncate(working, 0)
	return os.RemoveAll(dir)
}

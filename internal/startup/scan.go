// Package startup reads zsh startup files without running them, finds the keys written there, and
// rewrites those files one safe step at a time.
package startup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

const (
	maxFile  = 1 << 20
	maxDepth = 10
	zshPath  = "/bin/zsh"
)

var roots = []string{".zshenv", ".zprofile", ".zshrc", ".zlogin"}

// Options says where to look. Managed reports whether another tool owns a file, so envctl must not
// change it.
type Options struct {
	Home    string
	ZDotDir string
	Managed func(path string) bool
}

type File struct {
	Path     string // the file itself, after following links
	Shown    string // the name the shell uses, with ~ for the home folder
	Target   string // the followed file, shown when it differs
	ReadOnly string // why envctl must not change it; empty when it may
	Exists   bool

	named    string // the path before following links
	zsh      *parser
	root     string
	rootLine int // the line in the root file that led here; its own line number for a root
	data     []byte
	lines    []string // without terminators
	ends     []string // "\n", or "" on an unterminated last line

	stop      int // the first line where the file stops for good, once stopKnown
	stopKnown bool
}

// Place is one line in one file. Line counts from 1.
type Place struct {
	File *File
	Line int
}

func (p Place) String() string { return fmt.Sprintf("%s, line %d", p.File.Shown, p.Line) }

type Key struct {
	Name   string
	Value  string
	Places []Place
	Likely bool
	// Elsewhere is set when a file that programs read without ~/.zshrc holds the key.
	Elsewhere bool
}

// Left is something envctl found and will not touch.
type Left struct {
	Name   string // empty for a whole file
	Place  Place
	Reason string
}

type Note struct {
	Name  string
	Place Place
}

type Scan struct {
	Keys  []*Key
	Left  []Left
	Notes []Note

	files []*File
	zshrc *File
	hook  int // the working loading line in ~/.zshrc, 0 when there is none
	set   map[string][]Place
	opts  Options
	zsh   parser
}

// Read finds the startup files and the keys in them. zsh is asked to parse the text, never to run it.
func Read(opts Options) (*Scan, error) {
	if opts.ZDotDir != "" && filepath.Clean(opts.ZDotDir) != filepath.Clean(opts.Home) {
		return nil, fmt.Errorf("your zsh files are in another folder (ZDOTDIR), which migrate does not support")
	}
	if _, err := os.Stat(zshPath); err != nil {
		return nil, fmt.Errorf("cannot find %s", zshPath)
	}
	s := &Scan{opts: opts, set: map[string][]Place{}}
	for _, root := range roots {
		path := filepath.Join(opts.Home, root)
		before := len(s.files)
		if err := s.load(path, root, 0, 0); err != nil {
			return nil, err
		}
		if root != ".zshrc" {
			continue
		}
		for _, f := range s.files {
			if f.Shown == "~/.zshrc" {
				s.zshrc = f
			}
		}
		if s.zshrc == nil && before == len(s.files) {
			if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
				s.zshrc = &File{Path: path, Shown: "~/.zshrc", root: root, named: path, zsh: &s.zsh}
			}
		}
	}
	if s.zshrc != nil {
		s.hook = s.findHook()
	}
	s.collect()
	s.markManaged()
	if s.zsh.err != nil {
		return nil, s.zsh.err
	}
	return s, nil
}

// markManaged asks about the files envctl might change, and no others.
func (s *Scan) markManaged() {
	asked := map[*File]bool{}
	ask := func(f *File) {
		if f == nil || asked[f] || f.ReadOnly != "" {
			return
		}
		asked[f] = true
		if s.opts.Managed(f.named) || f.Path != f.named && s.opts.Managed(f.Path) {
			f.ReadOnly = managedReason
		}
	}
	for _, key := range s.Keys {
		for _, place := range key.Places {
			ask(place.File)
		}
	}
	for _, note := range s.Notes {
		ask(note.Place.File)
	}
	if len(s.Keys)+len(s.Notes) > 0 {
		ask(s.zshrc)
	}
}

const managedReason = "chezmoi manages this file"

func (s *Scan) show(path string) string {
	for _, home := range []string{s.opts.Home, resolved(s.opts.Home)} {
		if rel, err := filepath.Rel(home, path); err == nil && rel != ".." && !strings.HasPrefix(rel, "../") {
			return "~/" + rel
		}
	}
	return path
}

func resolved(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

func projectFile(path string) bool {
	base := filepath.Base(path)
	return base == ".env" || base == ".envrc" || strings.HasPrefix(base, ".env.")
}

// load reads one file and those it loads. Problems with one file are listed and do not stop the rest.
func (s *Scan) load(path, root string, rootLine, depth int) error {
	at := &File{Path: path, Shown: s.show(path), root: root, rootLine: rootLine, named: path, zsh: &s.zsh}
	leave := func(reason string) error {
		s.Left = append(s.Left, Left{Place: Place{File: at}, Reason: reason})
		return nil
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if projectFile(path) {
		return leave("A project's file. envctl did not open it.")
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return leave("envctl could not follow this link.")
	}
	if projectFile(real) {
		return leave("It links to a project's file. envctl did not open it.")
	}
	if depth > 0 && !strings.HasPrefix(real, resolved(s.opts.Home)+"/") {
		return nil // Homebrew's and the system's files hold no personal keys.
	}
	if slices.ContainsFunc(s.files, func(f *File) bool { return f.Path == real }) {
		return nil
	}
	info, err := os.Stat(real)
	if err != nil {
		return leave("envctl could not read it.")
	}
	if !info.Mode().IsRegular() {
		return leave("It is not a regular file.")
	}
	if info.Size() > maxFile || depth > maxDepth {
		return leave("It is too large or too deeply nested to check.")
	}
	data, err := os.ReadFile(real)
	if err != nil {
		return leave("envctl could not read it.")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return leave("It is not a text file.")
	}
	at.Path, at.Exists = real, true
	if shown := s.show(real); shown != at.Shown {
		at.Target = shown
	}
	at.setData(data)
	at.ReadOnly = readOnly(info)
	s.files = append(s.files, at)

	for i, line := range at.lines {
		if isComment(line) {
			continue
		}
		if zdotdir.MatchString(line) {
			return fmt.Errorf("%s, line %d sets ZDOTDIR, and migrate does not support zsh files in another folder", at.Shown, i+1)
		}
		target, plain, found := s.loads(line)
		if !found {
			continue
		}
		next := rootLine
		if depth == 0 {
			next = i + 1
		}
		if (!plain || !at.standsAlone(i)) && !projectFile(target) {
			inHome := strings.HasPrefix(s.show(target), "~/")
			if _, err := os.Stat(target); err == nil && inHome {
				s.Left = append(s.Left, Left{Place: Place{File: at, Line: i + 1}, Reason: "It loads " + s.show(target) + " inside a longer command or block. envctl did not check that file."})
			}
			continue
		}
		if err := s.load(target, root, next, depth+1); err != nil {
			return err
		}
	}
	return nil
}

var (
	zdotdir  = regexp.MustCompile(`(?:^|[\s;&|({])ZDOTDIR=`)
	pathWord = `("[^"$` + "`" + `\\]*"|"\$\{?HOME\}?/[^"$` + "`" + `\\]*"|'[^']*'|\$\{?HOME\}?/[A-Za-z0-9_./@%+,-]*|~?/[A-Za-z0-9_./@%+,-]*)`
	loadCmd  = `(?:source|\.|builtin[ \t]+source)[ \t]+` + pathWord
	anyLoad  = regexp.MustCompile(`(?:^|[\s;&|({])` + loadCmd)
	oneLoad  = regexp.MustCompile(`^[ \t]*` + loadCmd + `[ \t]*;?[ \t]*(?:#.*)?$`)
	test     = `(?:\[[ \t]+-[efrs][ \t]+` + pathWord + `[ \t]+\]|\[\[[ \t]+-[efrs][ \t]+` + pathWord + `[ \t]+\]\]|test[ \t]+-[efrs][ \t]+` + pathWord + `)`
	andLoad  = regexp.MustCompile(`^[ \t]*` + test + `[ \t]*&&[ \t]*` + loadCmd + `[ \t]*;?[ \t]*(?:#.*)?$`)
	ifLoad   = regexp.MustCompile(`^[ \t]*if[ \t]+` + test + `[ \t]*;[ \t]*then[ \t]+` + loadCmd + `[ \t]*;[ \t]*fi[ \t]*(?:#.*)?$`)
)

// loads reports the literal path a line loads, and whether the whole line does nothing else.
func (s *Scan) loads(line string) (path string, plain, found bool) {
	if m := oneLoad.FindStringSubmatch(line); m != nil {
		path, ok := s.expand(m[1])
		return path, true, ok
	}
	for _, guarded := range []*regexp.Regexp{andLoad, ifLoad} {
		if m := guarded.FindStringSubmatch(line); m != nil {
			path, ok := s.expand(m[4])
			tested, _ := s.expand(m[1] + m[2] + m[3])
			return path, tested == path, ok
		}
	}
	if m := anyLoad.FindStringSubmatch(line); m != nil {
		path, ok := s.expand(m[1])
		return path, false, ok
	}
	return "", false, false
}

func (s *Scan) expand(word string) (string, bool) {
	quoted := word != "" && (word[0] == '"' || word[0] == '\'')
	if quoted {
		single := word[0] == '\''
		word = word[1 : len(word)-1]
		if single || !strings.HasPrefix(word, "$") {
			return filepath.Clean(word), filepath.IsAbs(word)
		}
	}
	for _, home := range []string{"~/", "$HOME/", "${HOME}/"} {
		if rest, ok := strings.CutPrefix(word, home); ok {
			return filepath.Join(s.opts.Home, rest), true
		}
	}
	return filepath.Clean(word), filepath.IsAbs(word)
}

func readOnly(info fs.FileInfo) string {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		if int(stat.Uid) != os.Getuid() {
			return "another user owns this file"
		}
		if stat.Nlink > 1 {
			return "this file has more than one hard link"
		}
	}
	if info.Mode().Perm()&0o200 == 0 {
		return "this file is read-only"
	}
	return ""
}

func (f *File) setData(data []byte) {
	f.data, f.lines, f.ends, f.stopKnown = data, nil, nil, false
	for line := range strings.Lines(string(data)) {
		text, terminated := strings.CutSuffix(line, "\n")
		end := ""
		if terminated {
			end = "\n"
		}
		f.lines, f.ends = append(f.lines, text), append(f.ends, end)
	}
}

// parser asks zsh about text. No answer is not a "no": the first failure to get one is kept, and
// nothing may be planned or changed after it.
type parser struct{ err error }

var parseTimeout = 30 * time.Second

// parses reports whether text is complete and well formed. -n parses without running anything, and
// the text goes through a pipe, so no copy of it reaches the disk or a process listing.
func (p *parser) parses(text string) bool {
	if p.err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), parseTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, zshPath, "-fns")
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Stdin = strings.NewReader(text)
	err := cmd.Run()
	var refused *exec.ExitError
	if err != nil && (!errors.As(err, &refused) || refused.ExitCode() != 1) {
		p.err = errors.New("zsh did not finish checking your startup files")
	}
	return err == nil
}

// complete reports whether a new command starts after the first n lines. zsh accepts an open
// here-document, so an unmatched parenthesis must also be seen as an error, not as its text.
func (f *File) complete(n int) bool {
	for i := n - 1; i >= 0; i-- {
		line := f.lines[i]
		if i == n-1 && strings.HasSuffix(line, `\`) && !isComment(line) {
			return false
		}
		if strings.TrimSpace(line) == "" || isComment(line) {
			continue
		}
		if continues.MatchString(line) {
			return false
		}
		break
	}
	text := strings.Join(f.lines[:n], "\n") + "\n"
	return f.zsh.parses(text) && !f.zsh.parses(text+")\n")
}

// standsAlone reports whether line i is a command of its own at the top level.
func (f *File) standsAlone(i int) bool { return f.complete(i) }

// leavesBefore reports whether the file stops for good before line n, at a top-level return, exit or
// exec. Nothing after that point runs.
func (f *File) leavesBefore(n int) bool {
	if !f.stopKnown {
		f.stop, f.stopKnown = len(f.lines), true
		for i, line := range f.lines {
			if leaves.MatchString(line) && f.standsAlone(i) {
				f.stop = i
				break
			}
		}
	}
	return f.stop < n
}

func (s *Scan) findHook() int {
	for i, line := range s.zshrc.lines {
		if hookLine.MatchString(line) && s.zshrc.standsAlone(i) && !s.zshrc.leavesBefore(i) {
			return i + 1
		}
	}
	return 0
}

const (
	whyStopped   = "The file stops before this line, so it has no effect."
	whyBlock     = "It sits inside a block or a longer command, such as an if."
	whyComputed  = "A command or another variable works out its value."
	whyUnusual   = "The line is written in a way envctl can't safely read."
	whyNotExport = "It isn't a plain export line."
	whyDiffers   = "It is set to more than one value."
	whyUnset     = "A startup file also unsets it."
	whyOtherWay  = "It is also set in a way envctl can't move."
	whyValue     = "envctl can't store this value."
	whyComment   = "It is commented out, and still readable."
)

func (s *Scan) collect() {
	type found struct {
		value  string
		reason string
		place  Place
	}
	byName := map[string][]found{}
	unset := map[string]bool{}
	var order []string
	for _, f := range s.files {
		for i, line := range f.lines {
			place := Place{File: f, Line: i + 1}
			if m := noteLine.FindStringSubmatch(line); m != nil {
				s.Notes = append(s.Notes, Note{Name: m[2], Place: place})
				continue
			}
			comment := isComment(line)
			if !comment && unsetLine.MatchString(line) {
				for _, name := range word.FindAllString(line, -1) {
					unset[name] = true
				}
			}
			a, plain := movable(line)
			seen := map[string]bool{}
			for _, m := range anySet.FindAllStringSubmatchIndex(line, -1) {
				name, after := line[m[2]:m[3]], line[m[1]:]
				if seen[name] || shellSetting(name) {
					continue
				}
				seen[name] = true
				if comment {
					value := strings.Trim(after, "\"' \t")
					if value != "" && value[0] != '$' && value[0] != '<' && likelyKey(name, value) {
						s.Left = append(s.Left, Left{Name: name, Place: place, Reason: whyComment})
					}
					continue
				}
				s.set[name] = append(s.set[name], place)
				if byName[name] == nil {
					order = append(order, name)
				}
				entry := found{place: place, value: strings.Trim(after, `"'`)}
				switch {
				case plain && name == a.name:
					entry.value = a.value
					if !f.standsAlone(i) {
						entry.reason = whyBlock
					} else if f.leavesBefore(i) {
						entry.reason = whyStopped
					} else if store.ValidateValue(a.value) != nil {
						entry.reason = whyValue
					}
				case strings.ContainsAny(after, "$`"):
					entry.reason = whyComputed
				case plainExport.MatchString(line):
					entry.reason = whyUnusual
				default:
					entry.reason = whyNotExport
				}
				byName[name] = append(byName[name], entry)
			}
		}
	}
	for _, name := range order {
		entries := byName[name]
		likely, reason, elsewhere := false, "", false
		for _, e := range entries {
			likely = likely || e.value != "" && likelyKey(name, e.value)
			elsewhere = elsewhere || e.place.File.root != ".zshrc"
			switch {
			case e.reason != "" && len(entries) > 1:
				reason = whyOtherWay
			case e.reason != "":
				reason = e.reason
			case e.value != entries[0].value && reason == "":
				reason = whyDiffers
			}
		}
		if reason == "" && unset[name] {
			reason = whyUnset
		}
		if reason == "" {
			key := &Key{Name: name, Value: entries[0].value, Likely: likely, Elsewhere: elsewhere}
			for _, e := range entries {
				key.Places = append(key.Places, e.place)
			}
			s.Keys = append(s.Keys, key)
			continue
		}
		if !likely {
			continue
		}
		for _, e := range entries {
			why := reason
			if e.reason != "" {
				why = e.reason
			}
			s.Left = append(s.Left, Left{Name: name, Place: e.place, Reason: why})
		}
	}
}

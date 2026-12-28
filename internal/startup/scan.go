// Package startup reads zsh startup files without running them, finds the keys written there, and
// rewrites those files one safe step at a time.
package startup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/rcverse/envctl/internal/render"
	"io/fs"
	"maps"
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
	rootLine int // the line in the root file that led here, 0 for a root file
	inZshrc  int // the first line of ~/.zshrc that leads here, 0 when none does
	data     []byte
	lines    []string // without terminators
	ends     []string // "\n", or "" on an unterminated last line

	elsewhere bool    // a file other than ~/.zshrc leads here too, or instead
	maybe     bool    // an earlier line can stop the shell before it loads this file
	loadsNext []*File // the files this one loads
	stops     map[*regexp.Regexp]int
	whole     map[int]bool // answers of complete
}

// Place is one line in one file. Line counts from 1.
type Place struct {
	File *File
	Line int
}

// whole is String for a sentence: a line of the screen never breaks inside the path.
func (p Place) whole() string { return fmt.Sprintf("%s, line %d", render.Whole(p.File.Shown), p.Line) }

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
	s := &Scan{opts: opts}
	for _, root := range roots {
		path := filepath.Join(opts.Home, root)
		before := len(s.files)
		if err := s.load(path, root, nil, 0, 0); err != nil {
			return nil, err
		}
		if root != ".zshrc" {
			continue
		}
		for _, f := range s.files {
			if f.Path == resolved(path) {
				s.zshrc = f
			}
		}
		if s.zshrc == nil && before == len(s.files) {
			if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
				s.zshrc = &File{Path: path, Shown: "~/.zshrc", root: root, named: path, zsh: &s.zsh}
				s.zshrc.setData(nil)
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
func (s *Scan) load(path, root string, from *File, line, depth int) error {
	at := &File{Path: path, Shown: s.show(path), root: root, named: path, zsh: &s.zsh, elsewhere: root != ".zshrc"}
	if from != nil {
		at.rootLine = from.rootLine
		if at.rootLine == 0 {
			at.rootLine = line
		}
		if root == ".zshrc" {
			at.inZshrc = at.rootLine
		}
		at.maybe = from.maybe || from.stopsBefore(line-1)
	}
	leave := func(reason string) error {
		s.Left = append(s.Left, Left{Place: Place{File: at}, Reason: reason})
		return nil
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	for hop, link := 0, path; hop < 10; hop++ {
		if projectFile(link) {
			if hop > 0 {
				return leave("It links to a project's file. envctl did not open it.")
			}
			return leave("A project's file. envctl did not open it.")
		}
		next, err := os.Readlink(link)
		if err != nil {
			break
		}
		if !filepath.IsAbs(next) {
			next = filepath.Join(filepath.Dir(link), next)
		}
		link = next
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
	if i := slices.IndexFunc(s.files, func(f *File) bool { return f.Path == real }); i >= 0 {
		if from != nil {
			from.loadsNext = append(from.loadsNext, s.files[i])
		}
		s.files[i].reachedAgain(root != ".zshrc", at.maybe, at.inZshrc)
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
	if from != nil {
		from.loadsNext = append(from.loadsNext, at)
	}

	for i, line := range at.lines {
		if isComment(line) {
			continue
		}
		if setsZdotdir(line) {
			return fmt.Errorf("%s, line %d sets ZDOTDIR, and migrate does not support zsh files in another folder", at.Shown, i+1)
		}
		target, plain, found := s.loads(line)
		if !found {
			continue
		}
		if (!plain || !at.standsAlone(i)) && !projectFile(target) {
			inHome := strings.HasPrefix(s.show(target), "~/")
			if _, err := os.Stat(target); err == nil && inHome {
				s.Left = append(s.Left, Left{Place: Place{File: at, Line: i + 1}, Reason: "It loads " + render.Whole(s.show(target)) + " inside a longer command or block. envctl did not check that file."})
			}
			continue
		}
		if err := s.load(target, root, at, i+1, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// reachedAgain notes a second way to the file, and so to the files it loads.
func (f *File) reachedAgain(elsewhere, maybe bool, inZshrc int) {
	line := f.inZshrc
	if line == 0 || inZshrc > 0 && inZshrc < line {
		line = inZshrc
	}
	if f.elsewhere == (f.elsewhere || elsewhere) && f.maybe == (f.maybe || maybe) && f.inZshrc == line {
		return
	}
	f.elsewhere, f.maybe, f.inZshrc = f.elsewhere || elsewhere, f.maybe || maybe, line
	for _, next := range f.loadsNext {
		next.reachedAgain(elsewhere, maybe, inZshrc)
	}
}

var (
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
	f.data, f.lines, f.ends, f.stops, f.whole = data, nil, nil, map[*regexp.Regexp]int{}, map[int]bool{}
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
	complaint, ok := p.check(text)
	return ok && complaint == ""
}

// refuses reports whether zsh finds this fault in text. Its message can quote the text, so it is
// compared and dropped.
func (p *parser) refuses(text, fault string) bool {
	complaint, ok := p.check(text)
	return ok && strings.Contains(complaint, fault)
}

func (p *parser) check(text string) (complaint string, ok bool) {
	if p.err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), parseTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, zshPath, "-fns")
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Stdin = strings.NewReader(text)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	var refused *exec.ExitError
	if err != nil && (!errors.As(err, &refused) || refused.ExitCode() != 1) {
		p.err = errors.New("zsh did not finish checking your startup files")
		return "", false
	}
	if err != nil {
		return "refused: " + stderr.String(), true
	}
	return "", true
}

// complete reports whether a new command starts after the first n lines. zsh also accepts text that
// ends in an open here-document, or in a loop or function that takes the next line as its body. An
// unmatched parenthesis must be seen as an error, not as the document's text, and "do" must not fit.
func (f *File) complete(n int) bool {
	if known, ok := f.whole[n]; ok {
		return known
	}
	f.whole[n] = f.finished(0, n)
	return f.whole[n]
}

func (f *File) finished(from, n int) bool {
	text := strings.Join(f.lines[from:n], "\n") + "\n"
	return !f.openLine(n) && f.zsh.parses(text) && !f.zsh.parses(text+")\n") && !f.zsh.parses(text+"do :\ndone\n")
}

// openLine reports whether the last line of code before line n goes on to the next one.
func (f *File) openLine(n int) bool {
	for i := n - 1; i >= 0; i-- {
		if isComment(f.lines[i]) {
			continue
		}
		text, _ := code(f.lines[i])
		if i == n-1 && strings.HasSuffix(f.lines[i], `\`) {
			return true
		}
		if strings.TrimSpace(text) != "" {
			return continues.MatchString(text)
		}
	}
	return false
}

// isCode reports whether zsh reads line i as commands, in a block or not, and not as the text of an
// open string or here-document. An unmatched parenthesis in its place is a syntax error only in code.
// zsh blames it only outside an if, so a few of those are closed first; deeper ones count as text.
func (f *File) isCode(i int) bool {
	before := strings.Join(f.lines[:i], "\n") + "\n"
	for depth := range 4 {
		if f.zsh.refuses(before+strings.Repeat("fi\n", depth)+")\n", "near `)'") {
			return true
		}
	}
	return false
}

// standsAlone reports whether line i is a command of its own at the top level.
func (f *File) standsAlone(i int) bool { return f.complete(i) }

// stopsBefore reports whether the file can end, or the shell can, before line n runs. A stop behind a
// condition counts. A return inside a function ends only that function. An exit or exec there counts
// when another line of the file calls the function.
func (f *File) stopsBefore(n int) bool { return f.firstStop(leaves) < n }

func (f *File) firstStop(kind *regexp.Regexp) int {
	if at, known := f.stops[kind]; known {
		return at
	}
	at := len(f.lines)
	for i, line := range f.lines {
		if isComment(line) {
			continue
		}
		_, bare := code(line)
		if !kind.MatchString(bare) || forScripts.MatchString(line) {
			continue
		}
		if name, start := f.functionAt(i); name != "" && (!leavesAll.MatchString(bare) || !f.calls(name, start)) {
			continue
		}
		at = i
		break
	}
	f.stops[kind] = at
	return at
}

// functionAt names the function that line i belongs to, and the line where it starts.
func (f *File) functionAt(i int) (string, int) {
	for start := i; start >= 0; start-- {
		_, bare := code(f.lines[start])
		header := function.FindStringSubmatch(bare)
		if header == nil || isComment(f.lines[start]) {
			continue
		}
		// With braces, only a line that closes one can end the function.
		braces, ended := strings.Contains(bare, "{"), false
		for n := start + 1; n <= i && !ended; n++ {
			_, last := code(f.lines[n-1])
			ended = (!braces || strings.Contains(last, "}")) && f.finished(start, n)
		}
		if !ended {
			return header[1] + header[2], start
		}
	}
	return "", 0
}

func (f *File) calls(name string, start int) bool {
	for i, line := range f.lines {
		_, bare := code(line)
		if i == start {
			_, bare, _ = strings.Cut(bare, "{")
		}
		if !isComment(line) && slices.Contains(strings.FieldsFunc(bare, func(c rune) bool { return strings.ContainsRune(" \t;&|(){}", c) }), name) {
			return true
		}
	}
	return false
}

// shellStops is the first line of ~/.zshrc after which the rest may not run.
func (s *Scan) shellStops() int {
	at := s.zshrc.firstStop(leaves)
	for _, f := range s.files {
		if f.inZshrc > 0 && f != s.zshrc && f.firstStop(leavesAll) < len(f.lines) {
			at = min(at, f.inZshrc-1)
		}
	}
	return at
}

func (s *Scan) findHook() int {
	for i, line := range s.zshrc.lines {
		if hookLine.MatchString(line) && s.zshrc.standsAlone(i) && i <= s.shellStops() {
			return i + 1
		}
	}
	return 0
}

const (
	whyStopped   = "The file can stop before this line, so envctl can't tell when it applies."
	whyBlock     = "The line is inside a block or a longer command, such as an if, so envctl can't move it."
	whyComputed  = "A command or another variable works out the value, so envctl can't move it."
	whyUnusual   = "The line is written in a way envctl can't safely read."
	whyNotExport = "It isn't a plain export line, so envctl can't move it."
	whyDiffers   = "Your files set it to more than one value, and envctl can't tell which one you want."
	whyValue     = "envctl can't save this value."
	whyComment   = "The line is commented out, but any program that reads the file can still read the key."
	whyInside    = "This line seems to have a key inside a longer text or command."
)

const (
	whyOtherValue = "This terminal has a different value for it. If a new terminal says this too, a line envctl can't see sets the key."
	whyLogin      = "This terminal doesn't have it. Only a login terminal reads this file. Start one with zsh -l, then run: envctl migrate"
	whyAbsent     = "This terminal doesn't have it. Open a new terminal window, then run: envctl migrate"
)

func whyBuilt(name string) string {
	return name + " holds its value too in this terminal, and envctl can't see what sets " + name + "."
}

// Disagrees says why the running terminal shows that the startup files do more with this key than envctl
// can read, or nothing when it agrees. The terminal has run every one of those files. saved gives the
// value envctl holds for a Shell key, or nothing.
func (s *Scan) Disagrees(key *Key, env []string, saved func(name string) string) string {
	here := map[string]string{}
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		here[name] = value
	}
	// Without a loading line, a value envctl holds came to the terminal some other way.
	loaded := func(name string) bool { return s.hook > 0 && here[name] != "" && here[name] == saved(name) }
	switch value, found := here[key.Name]; {
	case !found && !slices.ContainsFunc(key.Places, func(p Place) bool { return p.File.everyShell() }):
		return whyLogin
	case !found:
		return whyAbsent
	case value != key.Value && !loaded(key.Name):
		return whyOtherValue
	}
	if len(key.Value) < traceable {
		return ""
	}
	for _, name := range slices.Sorted(maps.Keys(here)) {
		if name != key.Name && strings.Contains(here[name], key.Value) && !s.explains(name, here[name], key) && !loaded(name) {
			return whyBuilt(name)
		}
	}
	return ""
}

// explains reports a line envctl can read that gives the other variable its value here, written out or
// by the key's name. usedTooEarly judges the second kind.
func (s *Scan) explains(name, value string, key *Key) bool {
	for _, f := range s.files {
		for _, line := range f.lines {
			if _, sets := uses(line, name); !sets {
				continue
			}
			if reads, _ := uses(line, key.Name); reads || strings.Contains(line, value) {
				return true
			}
		}
	}
	return false
}

// everyShell reports whether any interactive zsh reads the file. Only a login one reads ~/.zprofile and
// ~/.zlogin.
func (f *File) everyShell() bool { return f.root == ".zshenv" || f.root == ".zshrc" || f.inZshrc > 0 }

// ChangedSince reports whether a file envctl read has changed since then, or can no longer be checked.
func (s *Scan) ChangedSince(then time.Time) bool {
	return slices.ContainsFunc(s.files, func(f *File) bool {
		file, err := os.Stat(f.Path)
		link, linkErr := os.Lstat(f.named) // a link can be pointed at another, older file
		return err != nil || linkErr != nil || !file.ModTime().Before(then) || !link.ModTime().Before(then)
	})
}

// traceable is the length from which a value inside another variable is no accident.
const traceable = 8

func whyOther(at Place) string {
	return "Another line may set or unset it in a way envctl can't move: " + at.whole() + "."
}

// collect sorts every line that sets a likely key into those that can move and those left alone. A
// name is shown only where it cannot be part of a value.
func (s *Scan) collect() {
	type entry struct {
		value, reason string
		place         Place
		text          bool // it may be part of a longer value
	}
	byName := map[string][]entry{}
	var order []string
	leave := func(name string, place Place, reason string) {
		s.Left = append(s.Left, Left{Name: name, Place: place, Reason: reason})
	}
	for _, f := range s.files {
		for i, line := range f.lines {
			place := Place{File: f, Line: i + 1}
			if m := noteLine.FindStringSubmatch(line); m != nil {
				s.Notes = append(s.Notes, Note{Name: m[2], Place: place})
				continue
			}
			if isComment(line) {
				if m := commented.FindStringSubmatch(line); m != nil {
					value := strings.Trim(m[3], "\"' \t\r")
					if value != "" && !strings.ContainsAny(value[:1], "$<=") && LikelyKey(m[2], value) {
						if (m[1] != "" || constant.MatchString(m[2])) && f.isCode(i) {
							leave(m[2], place, whyComment)
						} else {
							leave("", place, whyComment)
						}
					}
				}
				continue
			}
			if a, plain := movable(line); plain {
				if shellSetting(a.name) {
					continue
				}
				e := entry{value: a.value, place: place}
				if !f.standsAlone(i) {
					e.reason, e.text = whyBlock, !f.isCode(i)
				} else if f.maybe || f.stopsBefore(i) {
					e.reason = whyStopped
				} else if store.ValidateValue(a.value) != nil {
					e.reason = whyValue
				}
				if byName[a.name] == nil {
					order = append(order, a.name)
				}
				byName[a.name] = append(byName[a.name], e)
				continue
			}
			s.leaveLine(line, place, leave)
		}
	}
	for _, name := range order {
		entries := byName[name]
		likely, reason, elsewhere := false, "", false
		for _, e := range entries {
			likely = likely || LikelyKey(name, e.value)
			elsewhere = elsewhere || e.place.File.elsewhere
			if e.reason != "" {
				reason = e.reason
			} else if e.value != entries[0].value && reason == "" {
				reason = whyDiffers
			}
		}
		own := func(place Place) bool {
			return slices.ContainsFunc(entries, func(e entry) bool { return e.place == place })
		}
		if at, changed := s.mayChange(name, own); changed && reason == "" {
			reason = whyOther(at)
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
			if e.text {
				leave("", e.place, whyInside)
				continue
			}
			leave(name, e.place, why)
		}
	}
}

// leaveLine lists the likely keys on a line envctl cannot move.
func (s *Scan) leaveLine(line string, place Place, leave func(string, Place, string)) {
	text, bare := code(line)
	inside := false
	named := map[string]bool{}
	for _, m := range assigned.FindAllStringSubmatchIndex(text, -1) {
		name, after := text[m[4]:m[5]], text[m[1]:]
		value := strings.TrimLeft(after, "\"'")
		if value == "" || !LikelyKey(name, value) {
			continue
		}
		// Only the start of a command, or a name spelled like a constant, is surely not a value.
		surely := m[2] >= 0 || constant.MatchString(name) && after[0] != '='
		if strings.ContainsRune(bare[m[4]:m[5]], 0) || !surely || !place.File.isCode(place.Line-1) {
			inside = true
			continue
		}
		if named[name] {
			continue
		}
		named[name] = true
		reason := whyNotExport
		if strings.ContainsAny(after, "$`") {
			reason = whyComputed
		} else if plainExport.MatchString(line) {
			reason = whyUnusual
		}
		leave(name, place, reason)
	}
	if inside && len(named) == 0 {
		leave("", place, whyInside)
	}
}

// mayChange finds a line, other than the key's own, that may set or unset the name.
func (s *Scan) mayChange(name string, own func(Place) bool) (Place, bool) {
	for _, f := range s.files {
		for i, line := range f.lines {
			place := Place{File: f, Line: i + 1}
			if _, changes := uses(line, name); changes && !own(place) {
				return place, true
			}
		}
	}
	return Place{}, false
}

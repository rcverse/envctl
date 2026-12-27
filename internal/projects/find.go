package projects

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode"

	"github.com/rcverse/envctl/internal/startup"
)

const maxFile = 1 << 20

const (
	whyLarge  = "It is too large to check."
	whyBinary = "It is not a text file."
	whyClosed = "envctl could not read it."
)

// Key is one value, however many lines hold it.
type Key struct {
	Name     string   // the one that most projects use
	Others   []string // its other names
	Value    string
	Projects []string // sorted, by their folders
}

// Found is what the .env files of one folder hold.
type Found struct {
	Files, Projects int
	Keys            []*Key // the ones in most projects first
	Left            []startup.Left

	files []file
}

type file struct {
	at    *startup.File
	lines []string
}

type finder struct {
	*Found
	folder, home string
	device       int32
	projects     map[string]project // by folder
	names        map[string]string  // by project
	lines        []found
}

type project struct{ id, name string }

type found struct {
	entry
	project string
}

// Find reads the .env files under a folder. It follows no link apart from the folder itself.
func Find(folder, home string) (*Found, error) {
	folder, err := filepath.Abs(folder)
	if err == nil {
		folder, err = filepath.EvalSymlinks(folder)
	}
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(folder)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("not a folder")
	}
	f := &finder{Found: &Found{}, folder: folder, home: resolved(home), device: device(info), projects: map[string]project{}, names: map[string]string{}}
	filepath.WalkDir(folder, f.visit)
	f.Projects = len(f.names)
	f.group()
	return f.Found, nil
}

func device(info fs.FileInfo) int32 {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return int32(stat.Dev)
	}
	return 0
}

// dependencies are folders that a tool fills with other people's code.
var dependencies = []string{"node_modules", "bower_components", "vendor", "site-packages", "venv", "virtualenv", "Pods", "Carthage"}

func (f *finder) visit(path string, d fs.DirEntry, err error) error {
	if err != nil {
		f.leave(path, whyClosed)
		return nil
	}
	if d.IsDir() {
		if path == f.folder {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || slices.Contains(dependencies, d.Name()) || path == filepath.Join(f.home, "Library") {
			return fs.SkipDir
		}
		if _, err := os.Lstat(filepath.Join(path, "pyvenv.cfg")); err == nil {
			return fs.SkipDir
		}
		if info, err := d.Info(); err == nil && device(info) != f.device {
			return fs.SkipDir
		}
		return nil
	}
	if !d.Type().IsRegular() || !envFile(d.Name()) {
		return nil
	}
	data, reason := readFile(path)
	if reason != "" {
		f.leave(path, reason)
		return nil
	}
	f.Files++
	at := &startup.File{Path: path, Shown: f.show(path)}
	text := string(data)
	f.files = append(f.files, file{at, strings.Split(text, "\n")})
	p := f.projectOf(filepath.Dir(path))
	f.names[p.id] = cmp.Or(f.names[p.id], p.name)
	for _, e := range read(text) {
		if e.reason != "" {
			f.Left = append(f.Left, startup.Left{Name: e.name, Place: startup.Place{File: at, Line: e.line}, Reason: e.reason})
		} else if !e.old {
			f.lines = append(f.lines, found{e, p.id})
		}
	}
	return nil
}

func (f *finder) leave(path, reason string) {
	f.Left = append(f.Left, startup.Left{Place: startup.Place{File: &startup.File{Path: path, Shown: f.show(path)}}, Reason: reason})
}

// envFile reports whether a file has the name of one that programs load. Samples hold no real keys.
func envFile(name string) bool {
	if name != ".env" && !strings.HasPrefix(name, ".env.") {
		return false
	}
	return !slices.ContainsFunc([]string{"example", "sample", "template", "dist", "default", "defaults", "tpl"}, func(end string) bool {
		return strings.HasSuffix(strings.ToLower(name), end)
	})
}

// readFile reads a whole text file. What is no regular file by now is not read, and cannot hold envctl up.
func readFile(path string) (data []byte, reason string) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, whyClosed
	}
	defer file.Close()
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, whyClosed
	}
	data, err = io.ReadAll(io.LimitReader(file, maxFile+1))
	switch {
	case err != nil:
		return nil, whyClosed
	case len(data) > maxFile:
		return nil, whyLarge
	case slices.Contains(data, 0):
		return nil, whyBinary
	}
	return data, ""
}

func resolved(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

func (f *finder) show(path string) string { return Show(path, f.home) }

// Show is a path for the screen, with ~ for the home folder. A folder's name can hold characters that would steer the
// terminal, so those do not pass.
func Show(path, home string) string {
	if rest, inside := strings.CutPrefix(path+"/", home+"/"); inside {
		path = strings.TrimSuffix("~/"+rest, "/")
	}
	return plain(path)
}

func plain(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return unicode.ReplacementChar
	}, text)
}

// projectOf finds the nearest folder upwards that holds .git, or else takes the folder itself. A home folder kept in Git
// is no project.
func (f *finder) projectOf(folder string) project {
	if known, ok := f.projects[folder]; ok {
		return known
	}
	p := project{id: folder, name: f.nameOf(folder)}
	for at := folder; at != f.home && at != "/"; at = filepath.Dir(at) {
		git := filepath.Join(at, ".git")
		info, err := os.Stat(git)
		if err != nil {
			continue
		}
		p.name = f.nameOf(at)
		if !info.IsDir() {
			if git = f.linkedGit(at); filepath.Base(git) == ".git" {
				p.name = f.nameOf(filepath.Dir(git))
			}
		}
		p.id = git
		// One folder can have several paths: through a link, or in other capitals.
		if info, err := os.Stat(git); err == nil {
			if stat, ok := info.Sys().(*syscall.Stat_t); ok {
				p.id = fmt.Sprint(stat.Dev, " ", stat.Ino)
			}
		}
		break
	}
	f.projects[folder] = p
	return p
}

// linkedGit reads the .git file of a worktree or a submodule. Git keeps the worktrees of a repository in its worktrees
// folder, so the path alone names the repository, and nothing at that path is opened.
func (f *finder) linkedGit(folder string) string {
	own := filepath.Join(folder, ".git")
	data, reason := readFile(own)
	path, found := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if reason != "" || !found {
		return own
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(folder, path)
	}
	if path = filepath.Clean(path); filepath.Base(filepath.Dir(path)) == "worktrees" {
		return filepath.Dir(filepath.Dir(path))
	}
	return own
}

// nameOf is a folder as the list of projects shows it.
func (f *finder) nameOf(folder string) string {
	if inside, ok := strings.CutPrefix(folder, f.folder+"/"); ok {
		return plain(inside)
	}
	return plain(filepath.Base(folder))
}

// group puts the lines with one value together, and keeps those that look like a key.
func (f *finder) group() {
	byValue := map[string][]found{}
	var values []string // in the order of the files, so that two runs show the same
	for _, line := range f.lines {
		if byValue[line.value] == nil {
			values = append(values, line.value)
		}
		byValue[line.value] = append(byValue[line.value], line)
	}
	for _, value := range values {
		lines := byValue[value]
		if !slices.ContainsFunc(lines, func(l found) bool { return l.likely }) {
			continue
		}
		k := &Key{Value: value}
		projects, uses, likely := map[string]bool{}, map[string]map[string]bool{}, map[string]bool{}
		for _, l := range lines {
			if uses[l.name] == nil {
				uses[l.name] = map[string]bool{}
				k.Others = append(k.Others, l.name)
			}
			if !projects[l.project] {
				k.Projects = append(k.Projects, f.names[l.project])
			}
			projects[l.project], uses[l.name][l.project], likely[l.name] = true, true, likely[l.name] || l.likely
		}
		slices.Sort(k.Projects)
		slices.SortFunc(k.Others, func(a, b string) int {
			if likely[a] != likely[b] {
				if likely[a] {
					return -1
				}
				return 1
			}
			return cmp.Or(len(uses[b])-len(uses[a]), strings.Compare(a, b))
		})
		k.Name, k.Others = k.Others[0], k.Others[1:]
		f.Keys = append(f.Keys, k)
	}
	slices.SortStableFunc(f.Keys, func(a, b *Key) int {
		return cmp.Or(len(b.Projects)-len(a.Projects), strings.Compare(a.Name, b.Name))
	})
}

// Places lists every line that holds a value, in a comment or inside a longer text too. A short value turns up in lines
// that have nothing to do with it, so it has none.
func (f *Found) Places(value string) []startup.Place {
	var places []startup.Place
	if len(value) < shortest {
		return nil
	}
	for _, file := range f.files {
		for i, line := range file.lines {
			if holds(line, value) {
				places = append(places, startup.Place{File: file.at, Line: i + 1})
			}
		}
	}
	return places
}

// holds reports whether a value stands in a line with nothing before or after it that could be more of the same value.
func holds(line, value string) bool {
	for from := 0; ; {
		at := strings.Index(line[from:], value)
		if at < 0 {
			return false
		}
		at += from
		end := at + len(value)
		if (at == 0 || !partOfKey(line[at-1])) && (end == len(line) || !partOfKey(line[end]) && line[end] != '=') {
			return true
		}
		from = at + 1
	}
}

func partOfKey(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

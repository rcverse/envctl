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
	Projects []string            // sorted, by their folders
	Under    map[string][]string // the projects that use each name
}

// Found is what the .env files of one folder hold.
type Found struct {
	Files, Projects int
	Keys            []*Key // the ones in most projects first
	Left            []startup.Left

	files []file
	live  map[string]bool // the values that a line sets now
}

type file struct {
	at    *startup.File
	lines []string
}

type finder struct {
	*Found
	folder, home  string
	homeInfo, lib fs.FileInfo // the home folder and its Library, whatever the letters of their paths
	device        int32
	projects      map[string]project // by folder
	ids           map[string]bool
	lines         []found
}

// project is what a file belongs to. Its id says which folders are one project, and can rest on what a .git file claims.
// Its name is always the folder that holds the file, so that no project can pass for another.
type project struct{ id, name string }

type found struct {
	entry
	project project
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
	f := &finder{Found: &Found{live: map[string]bool{}}, folder: folder, home: resolved(home), device: device(info), projects: map[string]project{}, ids: map[string]bool{}}
	f.homeInfo, _ = os.Stat(f.home)
	f.lib, _ = os.Stat(filepath.Join(f.home, "Library"))
	filepath.WalkDir(folder, f.visit)
	f.Projects = len(f.ids)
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
		if strings.HasPrefix(d.Name(), ".") || slices.ContainsFunc(dependencies, func(name string) bool { return strings.EqualFold(name, d.Name()) }) {
			return fs.SkipDir
		}
		if _, err := os.Lstat(filepath.Join(path, "pyvenv.cfg")); err == nil {
			return fs.SkipDir
		}
		if info, err := d.Info(); err == nil && (device(info) != f.device || os.SameFile(info, f.lib)) {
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
	f.ids[p.id] = true
	for _, e := range read(text) {
		if e.reason != "" {
			f.Left = append(f.Left, startup.Left{Name: e.name, Place: startup.Place{File: at, Line: e.line}, Reason: e.reason})
		} else if !e.old && !neverKey(e.name) {
			f.lines = append(f.lines, found{e, p})
			f.live[e.value] = true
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
	text = strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune("\u115f\u1160\u2800\u3164\uffa0", r): // printable, and blank
			return unicode.ReplacementChar
		case r == '\ufe0f': // makes some terminals draw the character before it wider
			return -1
		case unicode.IsPrint(r):
			return r
		}
		return unicode.ReplacementChar
	}, text)
	// Spaces in a row could move the rest of a name to a line of its own, and "envctl " starts a command to copy.
	return strings.NewReplacer("  ", "␣␣", "envctl ", "envctl␣").Replace(text)
}

// projectOf finds the nearest folder upwards that holds .git, or else takes the folder itself. A home folder kept in Git
// is no project.
func (f *finder) projectOf(folder string) project {
	if known, ok := f.projects[folder]; ok {
		return known
	}
	p := project{id: folder, name: f.nameOf(folder)}
	for at := folder; at != "/"; at = filepath.Dir(at) {
		if info, err := os.Stat(at); err == nil && os.SameFile(info, f.homeInfo) {
			break
		}
		git := filepath.Join(at, ".git")
		info, err := os.Stat(git)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			git = linkedGit(at)
		}
		p = project{id: git, name: f.nameOf(at)}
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

// linkedGit reads the .git file of a worktree, a submodule or a repository kept elsewhere, and gives the repository's own
// folder. Git keeps the worktrees of a repository in its worktrees folder, so the path alone names it, and nothing at that
// path is opened.
func linkedGit(folder string) string {
	own := filepath.Join(folder, ".git")
	data, reason := readFile(own)
	path, found := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if reason != "" || !found {
		return own
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(folder, path)
	}
	path = filepath.Clean(path)
	// A repository has its own objects, and a worktree uses those of its repository.
	if _, err := os.Stat(filepath.Join(path, "objects")); err != nil && filepath.Base(filepath.Dir(path)) == "worktrees" {
		return filepath.Dir(filepath.Dir(path))
	}
	return path
}

// nameOf is a folder as the list of projects shows it.
func (f *finder) nameOf(folder string) string {
	name, inside := strings.CutPrefix(folder, f.folder+"/")
	if !inside {
		name = filepath.Base(folder)
	}
	if name = plain(name); strings.Contains(name, ",") { // commas part the names in a list
		name = "“" + name + "”"
	}
	return name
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
		k := &Key{Value: value, Under: map[string][]string{}}
		projects, uses, likely := map[string]bool{}, map[string]map[string]bool{}, map[string]bool{}
		for _, l := range lines {
			if uses[l.name] == nil {
				uses[l.name] = map[string]bool{}
				k.Others = append(k.Others, l.name)
			}
			if !uses[l.name][l.project.id] {
				k.Under[l.name] = append(k.Under[l.name], l.project.name)
			}
			if !projects[l.project.id] {
				k.Projects = append(k.Projects, l.project.name)
			}
			projects[l.project.id], uses[l.name][l.project.id], likely[l.name] = true, true, likely[l.name] || l.likely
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

// Reread takes the files as they are now, so that Sets and Places tell no old story. It looks for no new files.
func (f *Found) Reread() {
	f.live = map[string]bool{}
	for i := range f.files {
		data, _ := readFile(f.files[i].at.Path) // no lines, when it cannot be read
		f.files[i].lines = strings.Split(string(data), "\n")
		for _, e := range read(string(data)) {
			if e.reason == "" && !e.old && !neverKey(e.name) {
				f.live[e.value] = true
			}
		}
	}
}

// Sets reports whether a line gives this value. A comment, or a longer value with the same text in it, does not.
func (f *Found) Sets(value string) bool { return f.live[value] }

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

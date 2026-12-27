package projects

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/startup"
)

const shared, other = "synthetic-shared-1", "synthetic-other-22"

// tree makes a home folder with these files. A path that ends in / is a folder.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for path, text := range files {
		full := filepath.Join(home, path)
		if strings.HasSuffix(path, "/") {
			os.MkdirAll(full, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func find(t *testing.T, home, folder string) *Found {
	t.Helper()
	found, err := Find(filepath.Join(home, folder), home)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func keys(found *Found) string {
	var out []string
	for _, k := range found.Keys {
		text := k.Name + " " + strings.Join(k.Projects, "+")
		if len(k.Others) > 0 {
			text += " also " + strings.Join(k.Others, "+")
		}
		out = append(out, text)
	}
	return strings.Join(out, ", ")
}

func places(list []startup.Place) string {
	var out []string
	for _, p := range list {
		out = append(out, p.String())
	}
	return strings.Join(out, " | ")
}

func TestFindReadsTheRightFiles(t *testing.T) {
	line := func(name string) string { return name + "_KEY=" + shared + "\n" }
	home := tree(t, map[string]string{
		"Dev/a/.env": line("A"), "Dev/a/.env.local": line("B"), "Dev/a/deep/er/.env.production.local": line("C"),
		// Not .env files, or samples of them.
		"Dev/a/prod.env": line("X"), "Dev/a/.envrc": line("X"), "Dev/a/.environment": line("X"), "Dev/a/.env.example": line("X"), "Dev/a/.env.local.sample": line("X"), "Dev/a/.env.template": line("X"),
		"Dev/a/.env.dist": line("X"), "Dev/a/.env.default": line("X"), "Dev/a/.env.defaults": line("X"), "Dev/a/.env.tpl": line("X"), "Dev/a/.env.Example": line("X"),
		// Not the user's own folders.
		"Dev/a/node_modules/p/.env": line("X"), "Dev/a/vendor/p/.env": line("X"), "Dev/a/.hidden/.env": line("X"), "Dev/a/py/pyvenv.cfg": "", "Dev/a/py/lib/.env": line("X"),
		"Library/x/.env": line("L"), "elsewhere/.env": line("E"), "Dev/a/.env.d/": "",
	})
	os.Symlink(filepath.Join(home, "elsewhere"), filepath.Join(home, "Dev/a/link"))
	os.Symlink(filepath.Join(home, "elsewhere/.env"), filepath.Join(home, "Dev/a/.env.link"))
	if err := syscall.Mkfifo(filepath.Join(home, "Dev/a/.env.pipe"), 0o644); err != nil {
		t.Fatal(err)
	}
	found := find(t, home, "Dev")
	if got, want := places(found.Places(shared)), "~/Dev/a/.env, line 1 | ~/Dev/a/.env.local, line 1 | ~/Dev/a/deep/er/.env.production.local, line 1"; got != want || found.Files != 3 || found.Left != nil {
		t.Errorf("%d files, %v:\n got %s\nwant %s", found.Files, found.Left, got, want)
	}
	if got := places(find(t, home, "").Places(shared)); strings.Contains(got, "Library") || !strings.Contains(got, "elsewhere") {
		t.Errorf("the home folder without ~/Library: %s", got)
	}
	// The folder that the user names is searched, whatever it is.
	for folder, want := range map[string]string{"Dev/a/node_modules": "node_modules/p", "Dev/a/.hidden": ".hidden/.env", "Library": "Library/x", "Dev/a/link": "elsewhere/.env", "Dev/a/py": "py/lib"} {
		if got := places(find(t, home, folder).Places(shared)); !strings.Contains(got, want) {
			t.Errorf("%s: found %q", folder, got)
		}
	}
	for _, folder := range []string{"nowhere", "Dev/a/.env"} {
		if _, err := Find(filepath.Join(home, folder), home); err == nil {
			t.Errorf("%s is no folder", folder)
		}
	}
}

func TestFindKnowsProjects(t *testing.T) {
	env := "A_KEY=" + shared + "\n"
	home := tree(t, map[string]string{"Dev/app/.env": env, "Dev/app/packages/web/.env": env, "Dev/loose/.env": env, "Dev/loose/part/.env": env, "Dev/fake/.git": "gitdir: /dev/zero\n", "Dev/fake/.env": env})
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", filepath.Join(home, "Dev/app"), "-c", "user.name=made up", "-c", "user.email=made-up@example.com"}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "GIT_CONFIG_NOSYSTEM=1"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "start")
	for _, folder := range []string{"Dev/app-two", "Dev/deep/app-three"} {
		git("worktree", "add", "-q", filepath.Join(home, folder))
		os.WriteFile(filepath.Join(home, folder, ".env"), []byte(env), 0o644)
	}
	if got, want := keys(find(t, home, "Dev")), "A_KEY app+fake+loose+loose/part"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// Some keep their settings in a repository that is the home folder. The projects in it are still projects.
	os.Mkdir(filepath.Join(home, ".git"), 0o755)
	if found := find(t, home, "Dev"); found.Projects != 4 {
		t.Errorf("%d projects under a home folder with .git, want 4", found.Projects)
	}
	// A folder inside a project belongs to it.
	if got := keys(find(t, home, "Dev/app/packages")); got != "A_KEY app" {
		t.Errorf("inside a project: %s", got)
	}
}

func TestFindGroupsByValue(t *testing.T) {
	for _, tc := range []struct {
		label string
		files map[string]string
		want  string
	}{
		{"one value in several projects", map[string]string{"a/.env": "A_KEY=" + shared, "b/.env": "A_KEY='" + shared + "'", "c/.env": "A_KEY=" + other}, "A_KEY a+b, A_KEY c"},
		{"twice in one project is one", map[string]string{"a/.env": "A_KEY=" + shared, "a/.env.local": "A_KEY=" + shared}, "A_KEY a"},
		{"its most common name", map[string]string{"a/.env": "Z_KEY=" + shared, "b/.env": "Z_KEY=" + shared, "c/.env": "A_KEY=" + shared}, "Z_KEY a+b+c also A_KEY"},
		{"more projects first, then by name", map[string]string{"a/.env": "B_KEY=" + shared + "\nC_KEY=" + other + "\nA_KEY=synthetic-third-3", "b/.env": "C_KEY=" + other}, "C_KEY a+b, A_KEY a, B_KEY a"},
		{"a plain name counts and does not win", map[string]string{"a/.env": "THING=" + shared, "b/.env": "THING=" + shared, "c/.env": "A_KEY=" + shared}, "A_KEY a+b+c also THING"},
		{"no key", map[string]string{"a/.env": "MODE=" + shared, "b/.env": "MODE=" + shared}, ""},
		{"a value that a later line replaces", map[string]string{"a/.env": "A_KEY=" + shared + "\nA_KEY=" + other, "b/.env": "A_KEY=" + shared}, "A_KEY a, A_KEY b"},
		{"a line that readers disagree on", map[string]string{"a/.env": "A_KEY=" + shared, "b/.env": "A_KEY=" + shared + ";"}, "A_KEY a"},
		{"a commented line", map[string]string{"a/.env": "A_KEY=" + shared, "b/.env": "# A_KEY=" + shared}, "A_KEY a"},
	} {
		home := tree(t, tc.files)
		if got := keys(find(t, home, "")); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.label, got, tc.want)
		}
	}
}

func TestPlacesHoldTheExactValue(t *testing.T) {
	home := tree(t, map[string]string{"a/.env": strings.Join([]string{
		"A_KEY=" + shared, "# OLD=" + shared, "URL=https://u:" + shared + "@h/x", "B=" + shared + ";", "C=" + shared + "9", "D=x" + shared, "E=" + shared + "-more", `F="` + shared + `" # twice ` + shared,
	}, "\n")})
	if got, want := places(find(t, home, "").Places(shared)), "~/a/.env, line 1 | ~/a/.env, line 2 | ~/a/.env, line 3 | ~/a/.env, line 4 | ~/a/.env, line 8"; got != want {
		t.Errorf("got %s", got)
	}
	if got := places(find(t, home, "").Places("twice")); got != "" {
		t.Errorf("a short value turns up at %s", got)
	}
}

func TestFindGoesOnPastWhatItCannotRead(t *testing.T) {
	big := "A_KEY=" + shared + "\n" + strings.Repeat("# filler\n", maxFile/9+1)
	home := tree(t, map[string]string{"big/.env": big, "binary/.env": "A_KEY=" + shared + "\x00", "locked/.env": "A_KEY=" + shared, "shut/x/.env": "", "unsure/.env": "PORT=1\nA_KEY=ab$cd-long-one\nB_KEY=" + other, "\x1b[31mred\u202e/.env": "A_KEY=`x-long-one`"})
	os.Chmod(filepath.Join(home, "locked/.env"), 0)
	os.Chmod(filepath.Join(home, "shut"), 0)
	t.Cleanup(func() { os.Chmod(filepath.Join(home, "shut"), 0o755) })
	found := find(t, home, "")
	var got []string
	for _, l := range found.Left {
		text := l.Place.File.Shown
		if l.Place.Line > 0 {
			text = l.Place.String()
		}
		got = append(got, strings.TrimSpace(l.Name+" "+text)+": "+l.Reason)
	}
	want := []string{
		"A_KEY ~/�[31mred�/.env, line 1: " + whyReaders, "~/big/.env: " + whyLarge, "~/binary/.env: " + whyBinary, "~/locked/.env: " + whyClosed, "~/shut: " + whyClosed, "A_KEY ~/unsure/.env, line 2: " + whyReaders,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") || keys(found) != "B_KEY unsure" {
		t.Errorf("left:\n%s\nkeys: %s", strings.Join(got, "\n"), keys(found))
	}
}

func TestFindChangesNothing(t *testing.T) {
	home := tree(t, map[string]string{"a/.env": "A_KEY=" + shared, "b/.env.local": "A_KEY=" + shared + "\r\n", "b/.git/": ""})
	old := time.Now().Add(-time.Hour)
	state := func() string {
		var out strings.Builder
		filepath.WalkDir(home, func(path string, d fs.DirEntry, _ error) error {
			info, _ := d.Info()
			data, _ := os.ReadFile(path)
			fmt.Fprintln(&out, path, info.Mode(), info.ModTime().UnixNano(), info.Sys().(*syscall.Stat_t).Ino, sha256.Sum256(data))
			return nil
		})
		return out.String()
	}
	filepath.WalkDir(home, func(path string, _ fs.DirEntry, _ error) error { return os.Chtimes(path, old, old) })
	before := state()
	find(t, home, "")
	if after := state(); after != before {
		t.Errorf("before:\n%s\nafter:\n%s", before, after)
	}
}

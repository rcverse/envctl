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
		"Dev/a/node_modules/p/.env": line("X"), "Dev/b/Node_Modules/p/.env": line("X"), "Dev/a/vendor/p/.env": line("X"), "Dev/a/.hidden/.env": line("X"), "Dev/a/py/pyvenv.cfg": "", "Dev/a/py/lib/.env": line("X"),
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
	// The same for a submodule and for a repository kept elsewhere, each with a worktree.
	os.MkdirAll(filepath.Join(home, "stores"), 0o755)
	git("init", "-q", "--separate-git-dir", filepath.Join(home, "stores/main.git"), filepath.Join(home, "Work/main"))
	git("-C", filepath.Join(home, "Work/main"), "commit", "-q", "--allow-empty", "-m", "start")
	git("-C", filepath.Join(home, "Work/main"), "worktree", "add", "-q", filepath.Join(home, "Work/two"))
	git("-C", filepath.Join(home, "Work/main"), "-c", "protocol.file.allow=always", "submodule", "add", "-q", filepath.Join(home, "Dev/app"), "lib")
	git("-C", filepath.Join(home, "Work/main/lib"), "worktree", "add", "-q", filepath.Join(home, "Work/lib-two"))
	for _, folder := range []string{"main", "two"} {
		os.WriteFile(filepath.Join(home, "Work", folder, ".env"), []byte("MAIN_KEY="+shared), 0o644)
	}
	for _, folder := range []string{"main/lib", "lib-two"} {
		os.WriteFile(filepath.Join(home, "Work", folder, ".env"), []byte("LIB_KEY="+other), 0o644)
	}
	if got := keys(find(t, home, "Work")); got != "LIB_KEY lib-two, MAIN_KEY main" {
		t.Errorf("repositories kept elsewhere: %s", got)
	}
	// "worktrees" can also be the name of somebody's own folder.
	os.MkdirAll(filepath.Join(home, "stores/worktrees"), 0o755)
	for _, name := range []string{"one", "other"} {
		git("init", "-q", "--separate-git-dir", filepath.Join(home, "stores/worktrees", name), filepath.Join(home, "Odd", name))
		git("-C", filepath.Join(home, "Odd", name), "commit", "-q", "--allow-empty", "-m", "start")
		os.WriteFile(filepath.Join(home, "Odd", name, ".env"), []byte("ODD_KEY="+shared), 0o644)
	}
	git("-C", filepath.Join(home, "Odd/one"), "worktree", "add", "-q", filepath.Join(home, "Odd/tree"))
	os.WriteFile(filepath.Join(home, "Odd/tree/.env"), []byte("ODD_KEY="+shared), 0o644)
	if got := keys(find(t, home, "Odd")); got != "ODD_KEY one+other" {
		t.Errorf("a folder called worktrees: %s", got)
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

// A project's .git file can name any folder. The list still says where the key really stands.
func TestNoProjectPassesForAnother(t *testing.T) {
	bad := "STRIPE_API_KEY=" + other + "\n"
	home := tree(t, map[string]string{
		"Dev/app/.git/": "", "Dev/app/.env": "STRIPE_API_KEY=" + shared, "Dev/blog/.git/": "", "Dev/blog/.env": "PORT=1",
		"Dev/evil/1/.git": "gitdir: ../../app/.git/worktrees/x\n", "Dev/evil/1/.env": bad, "Dev/evil/2/.git": "gitdir: ../../blog/.git\n", "Dev/evil/2/.env": bad,
		"Dev/evil/3/.git": "gitdir: /nowhere/shop (your main project)/.git/worktrees/x\n", "Dev/evil/3/.env": bad,
	})
	if got, want := keys(find(t, home, "Dev")), "STRIPE_API_KEY evil/1+evil/2+evil/3, STRIPE_API_KEY app"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestFindStaysInItsPlace(t *testing.T) {
	env := "A_KEY=" + shared
	home := tree(t, map[string]string{"me/Library/x/.env": env, "me/a/.env": env, "me/.git/": ""})
	other := filepath.Join(home, "ME") // the same folder, unless the disk tells capitals apart
	if _, err := os.Stat(other); err == nil {
		found, err := Find(other, filepath.Join(home, "me"))
		if err != nil || found.Files != 1 || keys(found) != "A_KEY a" {
			t.Errorf("the home folder in capitals: %d files, %s, %v", found.Files, keys(found), err)
		}
	}
	f := &finder{Found: &Found{live: map[string]bool{}}, folder: home, home: home, device: -1, projects: map[string]project{}, ids: map[string]bool{}}
	filepath.WalkDir(home, f.visit)
	if f.Files != 0 {
		t.Error("another disk was entered")
	}
	// These can take the place of a file after the search has seen it.
	pipe, link := filepath.Join(home, "pipe"), filepath.Join(home, "link")
	syscall.Mkfifo(pipe, 0o644)
	os.Symlink(filepath.Join(home, "me/a/.env"), link)
	for _, path := range []string{pipe, link, home, "/dev/zero"} {
		done := make(chan string, 1)
		go func() { _, reason := readFile(path); done <- reason }()
		select {
		case reason := <-done:
			if reason != whyClosed {
				t.Errorf("%s was read: %q", filepath.Base(path), reason)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s held the search up", filepath.Base(path))
		}
	}
}

func TestNamesCannotSteerTheScreen(t *testing.T) {
	env := "A_KEY=" + shared
	home := tree(t, map[string]string{"a\x1b[2J\u202e/.env": env, "b      ✓ SAFE/.env": env, "envctl run --only X -- sh/.env": env, "\u26a0\ufe0f c/.env": env, "one, two/.env": env, "x\u2800\u3164y/.env": env})
	found := find(t, home, "")
	want := "A_KEY a�[2J�+b␣␣␣␣␣␣✓ SAFE+envctl␣run --only X -- sh+x��y+“one, two”+⚠ c"
	if got := keys(found); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := keys(find(t, home, "a\x1b[2J\u202e")); got != "A_KEY a�[2J�" {
		t.Errorf("the folder itself: %q", got)
	}
	if got := places(found.Places(shared)); strings.ContainsAny(got, "\x1b\u202e\ufe0f") || strings.Contains(got, "  ") || strings.Contains(got, "envctl ") {
		t.Errorf("places: %q", got)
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
		{"a public setting has no vote", map[string]string{"a/.env": "A_KEY=" + shared, "b/.env": "NEXT_PUBLIC_A=" + shared, "c/.env": "HTTPS_PROXY=" + shared}, "A_KEY a"},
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

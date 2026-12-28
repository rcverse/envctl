package cli

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

// sourceMessages reads the plain format of every exit.New in the source, and of every Say.
func sourceMessages(t *testing.T) (plain, say map[string]string) {
	t.Helper()
	plain, say = map[string]string{}, map[string]string{}
	err := filepath.WalkDir("internal", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "acceptance.go") {
			return err
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		constants := map[string]string{"skillUsage": skillUsage, "entryUsage": entryUsage}
		var text func(ast.Expr) (string, bool)
		text = func(e ast.Expr) (string, bool) {
			switch e := e.(type) {
			case *ast.BasicLit:
				return constant.StringVal(constant.MakeFromLiteral(e.Value, e.Kind, 0)), true
			case *ast.BinaryExpr:
				left, ok := text(e.X)
				right, more := text(e.Y)
				return left + right, ok && more
			case *ast.Ident:
				value, ok := constants[e.Name]
				return value, ok
			}
			return "", false
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			function, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			where := files.Position(call.Pos()).String()
			owner, _ := function.X.(*ast.Ident)
			if function.Sel.Name == "New" && owner != nil && owner.Name == "exit" {
				format, known := text(call.Args[1])
				if !known {
					t.Errorf("%s: envctl's message is not a constant, so no test reads it", where)
				}
				plain[format] = where
			}
			if function.Sel.Name == "Say" {
				format, known := text(call.Args[0])
				if !known { // its other parts are checked below, by running the code that joins them
					return true
				}
				say[format] = where
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return plain, say
}

// termsToAvoid is the table in docs/design.md, as one pattern.
var termsToAvoid = sync.OnceValue(func() *regexp.Regexp {
	design, err := os.ReadFile("docs/design.md")
	_, table, found := strings.Cut(string(design), "\n| Avoid | Say |\n|---|---|\n")
	table, _, closed := strings.Cut(table, "\n\n")
	var terms []string
	for _, row := range strings.Split(table, "\n") {
		for _, term := range strings.Split(strings.Split(row+"||", "|")[1], ",") {
			terms = append(terms, regexp.QuoteMeta(strings.TrimSpace(term)))
		}
	}
	if err != nil || !found || !closed || len(terms) < 25 {
		panic(fmt.Sprintf("docs/design.md has no table of terms to avoid, or a short one: %q, %v", terms, err))
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(terms, "|") + `)(?:s|d|ed)?\b`)
})

var typedText = regexp.MustCompile(`✦ ENVCTL / [A-Z]+|envctl-index v1|envctl(?: --[a-z-]+)* [a-z-]+|--[a-z-]+|ENVCTL_[A-Z]+|[~/][^ ]*/[^ ]*`)

// avoided finds the first term to avoid in a text, apart from commands, options, settings and paths, which are names.
func avoided(text string) string {
	return termsToAvoid().FindString(typedText.ReplaceAllString(text, ""))
}

func TestTermsToAvoidAreFound(t *testing.T) {
	for text, want := range map[string]string{
		"Its Scope changed.": "Scope", "two credentials": "credentials", "an archived key": "archived", "Policies": "Policies", "The index.": "index",
		"envctl scope NAME shell": "", "add --scope shell": "", "envctl --no-tui scope NAME": "", "restored": "", "refreshed": "", "a telescope": "",
	} {
		if got := avoided(text); got != want {
			t.Errorf("in %q the test finds %q, want %q", text, got, want)
		}
	}
}

// TestNoScreenUsesATermToAvoid reads every text in the source that can reach a person: each string with a space in it, apart
// from help, which has its own test, and from what only scripts read.
func TestNoScreenUsesATermToAvoid(t *testing.T) {
	read := 0
	for _, folder := range []string{"cli", "startup", "projects", "doctor", "store", "skill", "archive"} {
		paths, err := filepath.Glob(filepath.Join("internal", folder, "*.go"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("no source in %s: %v", folder, err)
		}
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "acceptance.go") || strings.HasSuffix(path, "cli/help.go") {
				continue
			}
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			plain := map[ast.Node]bool{} // what scripts read
			ast.Inspect(file, func(node ast.Node) bool {
				if plain[node] {
					return false
				}
				switch node := node.(type) {
				case *ast.CallExpr:
					name, owner := "", ""
					switch function := node.Fun.(type) {
					case *ast.SelectorExpr:
						name = function.Sel.Name
						if of, ok := function.X.(*ast.Ident); ok {
							owner = of.Name
						}
					case *ast.Ident:
						name = function.Name
					}
					switch {
					case owner == "exit" && name == "New", owner == "fmt" && strings.HasPrefix(name, "Fprint"), owner == "regexp", owner == "strings" && name != "Join":
						for _, arg := range node.Args {
							plain[arg] = true
						}
					case name == "record":
						plain[node.Args[2]] = true
					case name == "archivePassphraseFailure":
						plain[node.Args[1]] = true
					}
				case *ast.KeyValueExpr:
					if key, ok := node.Key.(*ast.Ident); ok && key.Name == "Plain" {
						plain[node.Value] = true
					} else if !ok {
						plain[node.Key] = true // a map from a plain message
					}
				case *ast.BasicLit:
					if node.Kind != token.STRING {
						return true
					}
					text := constant.StringVal(constant.MakeFromLiteral(node.Value, node.Kind, 0))
					if !strings.Contains(text, " ") {
						return true
					}
					read++
					if term := avoided(text); term != "" && !scriptsRead[text] {
						t.Errorf("%s: a screen says %q: %q", files.Position(node.Pos()), term, text)
					}
				}
				return true
			})
		}
	}
	for _, script := range []string{entry.Script("/d", "NAME", true, time.Minute, ""), entry.PeekScript("/d", "NAME", true, time.Minute)} {
		for _, text := range regexp.MustCompile(`'[^'\n]* [^'\n]*'|"[^"\n]* [^"\n]*"`).FindAllString(script, -1) {
			read++
			if term := avoided(regexp.MustCompile(`\$\{[^}]*\}|\$\w+`).ReplaceAllString(strings.ReplaceAll(text, `\_\`, " "), "")); term != "" {
				t.Errorf("a window says %q: %s", term, text)
			}
		}
	}
	if read < 500 {
		t.Errorf("read only %d texts", read)
	}
}

// scriptsRead holds plain texts that stand where the code cannot show that only scripts read them.
var scriptsRead = map[string]bool{
	"is not in the names index":                           true, // a skipped key
	"is indexed but missing from the Keychain":            true,
	"is not in the export-visible archive selection":      true,
	"no archive was created":                              true,
	"index update failed":                                 true, // inside a longer plain message
	entryUsage:                                            true,
	"envctl-index v1":                                     true, // the first line of the file with the names
	"invalid name %q: names match [A-Za-z_][A-Za-z0-9_]*": true, // a screen says badName
	"backup does not cover the current name-and-policy set — run: envctl backup":      true,
	"invalid value for credential: values are non-empty, single-line printable ASCII": true,
	"%s: archived policy %s; keep current (default) [k] / overwrite archived [o]? ":   true,
}

var verbs = regexp.MustCompile(`%(\[\d\])?[sqvd]`)

// sampleArgs holds one argument for each verb, and each is a word envctl changes elsewhere.
func sampleArgs(format string) []any {
	var args []any
	for i, verb := range verbs.FindAllString(format, -1) {
		switch verb[len(verb)-1] {
		case 'd':
			args = append(args, 7)
		case 'v':
			args = append(args, errors.New("the reason given"))
		default:
			args = append(args, fmt.Sprintf("my_archive_index_%d", i))
		}
	}
	return args
}

func TestWordingOfEveryMessage(t *testing.T) {
	plain, say := sourceMessages(t)
	if len(plain) < 120 || len(say) < 2 {
		t.Fatalf("read only %d messages and %d attended ones from the source", len(plain), len(say))
	}
	for format := range said {
		if _, used := plain[format]; !used {
			t.Errorf("no message has this format any more: %q", format)
		}
	}
	check := func(format, where string, saying bool) {
		t.Helper()
		args := sampleArgs(format)
		message := exit.New(exitUsage, format, args...)
		if saying {
			message = exit.New(exitUsage, "plain").Say(format, args...)
		}
		_, first, details := attended(message)
		lines := append([]string{first}, details...)
		text := strings.ReplaceAll(strings.Join(lines, "\n"), "\x00", " ")
		rest := regexp.MustCompile(`"?my_archive_index_\d"?`).ReplaceAllString(text, "NAME")
		if avoided(rest) != "" || strings.Contains(text, "%!") {
			t.Errorf("%s: %q reads %q", where, format, text)
		}
		for i, line := range strings.Split(rest, "\n") {
			if i > 0 && (strings.Contains(line, "envctl ") || strings.HasPrefix(line, "--")) {
				continue
			}
			if !regexp.MustCompile(`^([A-Z0-9-]|(envctl|macOS)('s)? )`).MatchString(line) || !strings.HasSuffix(line, ".") || strings.HasSuffix(line, "..") {
				t.Errorf("%s: %q is not a sentence: %q", where, format, line)
			}
		}
	}
	for format, where := range plain {
		if format != "%s; %s" {
			check(format, where, false)
		}
	}
	for format, where := range say {
		check(format, where, true)
	}
}

func TestWordingKeepsNamesAndPaths(t *testing.T) {
	t.Setenv("HOME", "/made/up")
	for _, tc := range []struct {
		err  error
		kind render.MessageKind
		want string
	}{
		{exit.New(exitUsage, "%s: credential went into the archive; try %q", "my_archive", "credential"), render.Fail, `my_archive: key went into the backup. Try "credential".`},
		{exit.New(exitSystem, "cannot install skill target %s", "/made/up/.agents/index archive"), render.Fail, "envctl could not install the skill at ~/.agents/index archive. Check that your account can write there."},
		{exit.New(exitSystem, "cannot install skill target %s", "/Volumes/made/up/x"), render.Fail, "envctl could not install the skill at /Volumes/made/up/x. Check that your account can write there."},
		{exit.New(exitUsage, "removal cancelled for %s; nothing was removed", "A"), render.Info, "Cancelled. Nothing was removed."},
		{exit.New(exitUsage, "unknown command %q\n  envctl --help", "a b"), render.Fail, `"a b" is not an envctl command.|To see every command: envctl --help`},
		{exit.New(exitSystem, "%s; no line was removed\n  Your keys are still in your files. Run again: envctl migrate", exit.Inner{Err: exit.New(exitSystem, "invalid names index record on line %d", 3)}), render.Fail, "Line 3 of envctl's list of names is damaged, so envctl cannot use the list. No line was removed.|Your keys are still in your files. To try again: envctl migrate"},
		{archivePassphraseFailure("backup", "passphrase entry cancelled"), render.Info, "Cancelled. No backup was made."},
		{errors.New("something nobody planned"), render.Fail, "Something nobody planned."},
	} {
		kind, first, details := attended(tc.err)
		got := strings.ReplaceAll(strings.Join(append([]string{first}, details...), "|"), "\x00", " ")
		if kind != tc.kind || got != tc.want {
			t.Errorf("%q reads %q (kind %d), want %q (kind %d)", tc.err, got, kind, tc.want, tc.kind)
		}
	}
	if _, first, _ := attended(exit.New(exitSystem, "cannot install skill target %s", "/x y")); !strings.Contains(first, render.Whole("/x y")) {
		t.Errorf("a line may break inside the path: %s", strconv.Quote(first))
	}
}

func TestWordingOfPassphraseFailures(t *testing.T) {
	for reason, words := range passphraseReasons {
		for command, outcome := range map[string]string{"backup": "No backup was made.", "load": "Nothing was loaded.", "restore": "Nothing was restored."} {
			if _, got, _ := attended(archivePassphraseFailure(command, reason)); got != words+" "+outcome {
				t.Errorf("%s, %s: %q", command, reason, got)
			}
		}
	}
}

func TestWordingLeavesPlainMessagesAlone(t *testing.T) {
	err := exit.New(exitUsage, "%s; %s", "a", "b").Say("Other words for %s.", "a")
	if err.Error() != "envctl: a; b" {
		t.Errorf("plain message = %q", err.Error())
	}
	if got := fmt.Sprintf("%s", exit.Inner{Err: err}); got != "a; b" {
		t.Errorf("quoted message = %q", got)
	}
}

// The advice for a damaged list must not cost the user a key: a line is corrected, and only a repeated one is deleted.
func TestAdviceForADamagedListKeepsTheKeys(t *testing.T) {
	_, _, damaged := attended(exit.New(exitSystem, "invalid names index record on line %d", 1))
	if text := strings.Join(damaged, " "); !strings.Contains(text, "Correct that line, and do not delete it.") || !strings.Contains(text, "envctl-index v1") || !strings.Contains(text, "export for Shell or hidden for Command") {
		t.Errorf("a damaged line: %q", text)
	}
	_, _, repeated := attended(exit.New(exitSystem, "duplicate name in the names index on line %d", 3))
	if text := strings.Join(repeated, " "); !strings.Contains(text, "Delete that line.") {
		t.Errorf("a repeated name: %q", text)
	}
}

// An example that a person or an agent copies must not print keys on the screen.
func TestHelpExamplesPrintNoKeys(t *testing.T) {
	prints := regexp.MustCompile(`(?m)^ *envctl(?: --[a-z-]+)* (?:export|load)\b.*$`)
	for _, name := range append([]string{"all"}, commandNames...) {
		text, _ := commandHelp(name)
		if name == "all" {
			text = fullHelp
		}
		_, examples, _ := strings.Cut(text, "\nExamples:\n")
		for _, line := range prints.FindAllString(examples, -1) {
			if !strings.HasSuffix(line, "--help") {
				t.Errorf("help %s: the example prints keys: %q", name, line)
			}
		}
	}
}

// Following that advice brings back every key, each with its choice of Shell or Command.
func TestAdviceForADamagedListWorks(t *testing.T) {
	s := &store.Store{Dir: t.TempDir()}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(s.NamesPath(), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, damaged := range []string{"envctl-indxe v1\nONE_KEY export\nTWO_KEY hidden\n", "envctl-index v1\nONE_KEY exprt\nTWO_KEY hidden\n"} {
		write(damaged)
		if _, err := s.ReadIndex(); err == nil {
			t.Fatalf("envctl reads a damaged list: %q", damaged)
		}
		write(strings.NewReplacer("indxe", "index", "exprt", "export").Replace(damaged))
		if index, err := s.ReadIndex(); err != nil || len(index) != 2 || index["ONE_KEY"] != store.Export || index["TWO_KEY"] != store.Hidden {
			t.Errorf("after the repair: %v, %v", index, err)
		}
	}
}

package cli

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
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
	old := regexp.MustCompile(`(?i)credential|archive|\bindex|\bstamp\b|\bpolicy\b|\bstored`)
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
		if old.MatchString(rest) || strings.Contains(text, "%!") {
			t.Errorf("%s: %q reads %q", where, format, text)
		}
		for i, line := range strings.Split(rest, "\n") {
			if i > 0 && (strings.Contains(line, "envctl ") || strings.HasPrefix(line, "--")) {
				continue
			}
			if !regexp.MustCompile(`^[A-Z0-9-]`).MatchString(line) || !strings.HasSuffix(line, ".") || strings.HasSuffix(line, "..") {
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
		{exit.New(exitSystem, "cannot install skill target %s", "/made/up/.agents/index archive"), render.Fail, "The skill could not be installed at ~/.agents/index archive."},
		{exit.New(exitSystem, "cannot install skill target %s", "/Volumes/made/up/x"), render.Fail, "The skill could not be installed at /Volumes/made/up/x."},
		{exit.New(exitUsage, "removal cancelled for %s; nothing was removed", "A"), render.Info, "Cancelled. Nothing was removed."},
		{exit.New(exitUsage, "unknown command %q\n  envctl --help", "a b"), render.Fail, `"a b" is not an envctl command.|envctl --help`},
		{exit.New(exitSystem, "%s; no line was removed\n  Your keys are still in your files. Run again: envctl migrate", exit.Inner{Err: exit.New(exitSystem, "invalid names index record on line %d", 3)}), render.Fail, "Line 3 of envctl's list is not valid. No line was removed.|Your keys are still in your files. Run again: envctl migrate"},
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

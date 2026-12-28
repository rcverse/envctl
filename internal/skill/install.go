package skill

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/operator-skill"
)

var BeforeTargetRecheck = func(Target) error { return nil }
var Rename = os.Rename
var RemoveAll = os.RemoveAll

type Target struct {
	Path        string
	Kind        string
	LinkTo      string
	State       string
	Fingerprint string
	Replaced    bool
}

func Apply(targets []Target) error {
	for i := range targets {
		if err := BeforeTargetRecheck(targets[i]); err != nil {
			return exit.New(exit.System, "cannot recheck skill target %s", targets[i].Path)
		}
		state, fingerprint, err := inspectSkillTarget(targets[i])
		if err != nil {
			return err
		}
		if state != targets[i].State || fingerprint != targets[i].Fingerprint {
			if state == "would_replace" {
				return exit.New(exit.Usage, "skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run\n  foreign content requires explicit --force after review", targets[i].Path)
			}
			return exit.New(exit.Usage, "skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run", targets[i].Path)
		}
		if targets[i].State == "current" {
			continue
		}
		if err := installSkillTarget(targets[i]); err != nil {
			return err
		}
		targets[i].Replaced = targets[i].State == "would_replace"
		targets[i].State = "installed"
	}
	return nil
}

func Targets(home, agent string) []Target {
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	switch agent {
	case "agents":
		return []Target{{Path: shared, Kind: "copy", State: "create"}}
	case "claude":
		return []Target{{Path: claude, Kind: "copy", State: "create"}}
	default:
		return []Target{
			{Path: shared, Kind: "copy", State: "create"},
			{Path: claude, Kind: "symlink", LinkTo: shared, State: "create"},
		}
	}
}

func Resolve(targets []Target) ([]Target, error) {
	for i := range targets {
		state, fingerprint, err := inspectSkillTarget(targets[i])
		if err != nil {
			return nil, err
		}
		targets[i].State = state
		targets[i].Fingerprint = fingerprint
	}
	return targets, nil
}

func inspectSkillTarget(target Target) (string, string, error) {
	fingerprint, err := fingerprintSkillTarget(target.Path)
	if err != nil {
		return "", "", exit.New(exit.System, "cannot inspect skill target %s", target.Path)
	}
	info, err := os.Lstat(target.Path)
	if os.IsNotExist(err) {
		return "create", fingerprint, nil
	}
	if err != nil {
		return "", "", exit.New(exit.System, "cannot inspect skill target %s", target.Path)
	}
	if target.Kind == "symlink" {
		if info.Mode()&os.ModeSymlink == 0 {
			return "would_replace", fingerprint, nil
		}
		// A link is current when the directory the filesystem reaches through it, relative or
		// absolute, chained or not, is the installed copy itself; a dangling link is not.
		reached, reachedErr := os.Stat(target.Path)
		installed, installedErr := os.Stat(target.LinkTo)
		if reachedErr == nil && installedErr == nil && os.SameFile(reached, installed) {
			return "current", fingerprint, nil
		}
		return "would_replace", fingerprint, nil
	}
	if !info.IsDir() {
		return "would_replace", fingerprint, nil
	}
	entries, err := os.ReadDir(target.Path)
	if err != nil {
		return "", "", exit.New(exit.System, "cannot inspect skill target %s", target.Path)
	}
	if len(entries) != 1 || entries[0].Name() != "SKILL.md" {
		return "would_replace", fingerprint, nil
	}
	content, err := os.ReadFile(filepath.Join(target.Path, "SKILL.md"))
	if err != nil {
		return "", "", exit.New(exit.System, "cannot inspect skill target %s", target.Path)
	}
	if string(content) == operator.Text {
		return "current", fingerprint, nil
	}
	return "would_replace", fingerprint, nil
}

func fingerprintSkillTarget(root string) (string, error) {
	if _, err := os.Lstat(root); os.IsNotExist(err) {
		return "missing", nil
	}
	hash := sha256.New()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(hash, "%q\x00%s\x00%d\x00", relative, info.Mode(), info.Size()); err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			linkTo, err := os.Readlink(path)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(hash, "%q\x00", linkTo)
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(hash, file)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func installSkillTarget(target Target) (result error) {
	parent := filepath.Dir(target.Path)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return exit.New(exit.System, "cannot install skill target %s", target.Path)
	}
	staging, err := os.MkdirTemp(parent, ".envctl-install-")
	if err != nil {
		return exit.New(exit.System, "cannot install skill target %s", target.Path)
	}
	priorLocation := ""
	retainStaging := false
	defer func() {
		if retainStaging {
			return
		}
		if err := RemoveAll(staging); err != nil {
			detail := fmt.Sprintf("cleanup failed; staging retained at %s", staging)
			words, paths := "envctl could not delete its working folder, %s. You can delete it.", []any{staging}
			if priorLocation != "" {
				detail += fmt.Sprintf("; prior target location: %s", priorLocation)
				words, paths = words+"\n  What was there before is at %s.", append(paths, priorLocation)
			}
			if result == nil {
				result = exit.New(exit.System, "skill target installed at %s, but %s", target.Path, detail).
					Say("The skill is installed at %s. "+words, append([]any{target.Path}, paths...)...)
				return
			}
			failed := exit.Inner{Err: result}
			result = exit.New(exit.System, "%s; %s", failed, detail).Say("%s "+words, append([]any{failed}, paths...)...)
		}
	}()
	staged := filepath.Join(staging, "target")
	switch target.Kind {
	case "copy":
		if err := os.Mkdir(staged, 0o755); err != nil {
			return exit.New(exit.System, "cannot install skill target %s", target.Path)
		}
		if err := os.WriteFile(filepath.Join(staged, "SKILL.md"), []byte(operator.Text), 0o644); err != nil {
			return exit.New(exit.System, "cannot install skill target %s", target.Path)
		}
	case "symlink":
		if err := os.Symlink(target.LinkTo, staged); err != nil {
			return exit.New(exit.System, "cannot install skill target %s", target.Path)
		}
	}
	previous := filepath.Join(staging, "previous")
	if _, err := os.Lstat(target.Path); err == nil {
		priorLocation = target.Path
		if err := Rename(target.Path, previous); err != nil {
			return exit.New(exit.System, "cannot install skill target %s", target.Path)
		}
		priorLocation = previous
	} else if !os.IsNotExist(err) {
		return exit.New(exit.System, "cannot install skill target %s", target.Path)
	} else {
		previous = ""
	}
	if err := Rename(staged, target.Path); err != nil {
		if previous != "" {
			if rollbackErr := Rename(previous, target.Path); rollbackErr != nil {
				retainStaging = true
				return exit.New(exit.System, "cannot install skill target %s; rollback failed; prior target preserved at %s", target.Path, previous)
			}
			priorLocation = target.Path
			return exit.New(exit.System, "cannot install skill target %s; prior target restored at %s", target.Path, target.Path)
		}
		return exit.New(exit.System, "cannot install skill target %s", target.Path)
	}
	return nil
}

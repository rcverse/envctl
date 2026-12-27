package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

// fakeSecurity emulates /usr/bin/security for tests. State lives in files
// under $FAKE_SECURITY_DIR/$service/$account, holding synthetic values only.
// It mirrors the real tool's verified mechanics: find exits 44 when the item
// is missing, add without -U refuses an existing item, and the -i command
// stream parses double-quote wrapped fields with backslash escapes. Values
// arrive only through the -i stream: a direct argv add is refused.
const fakeSecurity = `#!/bin/bash
set -u
dir=${FAKE_SECURITY_DIR:?FAKE_SECURITY_DIR not set}

parse_as() {
  account=""; service=""
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -a) account=${2:-}; shift 2;;
      -s) service=${2:-}; shift 2;;
      *) shift;;
    esac
  done
}

block_index() {
  local path=${FAKE_SECURITY_BLOCK_INDEX:-}
  if [[ -n $path && $cmd == "${FAKE_SECURITY_BLOCK_INDEX_ON:--i}" && ! -d $path ]]; then
    if [[ -f $path ]]; then
      mv "$path" "$path.before"
    fi
    mkdir "$path"
  fi
}

cmd=${1:-}
case "$cmd" in
dump-keychain)
  [[ -n ${FAKE_SECURITY_EXIT_ENUM:-} ]] && exit "$FAKE_SECURITY_EXIT_ENUM"
  # The real listing breaks off when an item goes while it runs.
  printf . >> "$dir/listings"
  if (( $(wc -c < "$dir/listings") <= ${FAKE_SECURITY_BROKEN_LISTINGS:-0} )); then
    echo "security: SecKeychainSearchCopyNext: An invalid record was encountered." >&2
    exit 1
  fi
  for service_dir in "$dir"/*; do
    [[ -d $service_dir ]] || continue
    svc=${service_dir##*/}
    for f in "$service_dir"/*; do
      [[ -f $f ]] || continue
      # The real listing can skip an item while another program writes to the Keychain.
      [[ ${f##*/} == "${FAKE_SECURITY_UNLISTED:-}" ]] && continue
      printf 'keychain: "synthetic.keychain"\n'
      printf '    "acct"<blob>="%s"\n' "${f##*/}"
      printf '    "svce"<blob>="%s"\n' "$svc"
    done
  done
  ;;
find-generic-password)
  [[ -n ${FAKE_SECURITY_EXIT_FIND:-} ]] && exit "$FAKE_SECURITY_EXIT_FIND"
  shift; parse_as "$@"
  if [[ -z $account ]]; then
    [[ -n ${FAKE_SECURITY_EXIT_ENUM:-} ]] && exit "$FAKE_SECURITY_EXIT_ENUM"
    [[ -d $dir/$service ]] || exit 44
    for f in "$dir/$service"/*; do
      [[ -f $f ]] || continue
      printf '    "acct"<blob>="%s"\n' "${f##*/}"
    done
    exit 0
  fi
  if [[ -f $dir/fail-readback ]]; then
    mv "$dir/fail-readback" "$dir/readback-failed"
    exit 1
  fi
  f="$dir/$service/$account"
  [[ -f $f ]] || exit 44
  cat "$f"
  ;;
delete-generic-password)
  [[ -n ${FAKE_SECURITY_EXIT_DELETE:-} ]] && exit "$FAKE_SECURITY_EXIT_DELETE"
  shift; parse_as "$@"
  f="$dir/$service/$account"
  [[ -f $f ]] || exit 44
  [[ -n ${FAKE_SECURITY_SKIP_DELETE:-} ]] && exit 0
  rm -f "$f" && block_index
  ;;
add-generic-password)
  echo "fake security: refusing argv add; values travel via the -i stream" >&2
  exit 1
  ;;
-i)
  [[ -n ${FAKE_SECURITY_EXIT_ADD:-} ]] && exit "$FAKE_SECURITY_EXIT_ADD"
  # The real tool takes 4095 characters as one command, and the rest of a longer line as the next.
  LC_ALL=C
  while IFS= read -r whole; do while [[ -n $whole ]]; do
    line=${whole:0:4095}; whole=${whole:4095}
    if (( $(tr -cd '"' <<< "${line//\\\"/}" | wc -c) % 2 )); then line+='"'; fi
    eval "set -- $line"
    [[ ${1:-} == "add-generic-password" ]] || exit 2
    shift
    account=""; service=""; value=""; update=0
    while [[ $# -gt 0 ]]; do
      case "$1" in
        -a) account=${2:-}; shift 2;;
        -s) service=${2:-}; shift 2;;
        -w) value=${2:-}; shift 2;;
        -U) update=1; shift;;
        *) shift;;
      esac
    done
    f="$dir/$service/$account"
    if [[ -f $f && $update -eq 0 ]]; then exit 45; fi
    [[ -n ${FAKE_SECURITY_MANGLE_ADD:-} ]] && value="${value}X"
    if [[ -n ${FAKE_SECURITY_PAUSE_ADD:-} ]]; then
      touch "$dir/mutation-ready"
      for ((attempt=0; attempt<300; attempt++)); do
        [[ -f $dir/mutation-release ]] && break
        /bin/sleep 0.01
      done
      [[ -f $dir/mutation-release ]] || exit 1
    fi
    mkdir -p "$dir/$service"
    printf '%s\n' "$value" > "$f"
    if [[ -n ${FAKE_SECURITY_FAIL_READBACK:-} && ! -f $dir/readback-failed ]]; then
      touch "$dir/fail-readback"
    fi
    block_index
  done; done
  ;;
*)
  exit 2
  ;;
esac
`

// newFakeStore installs the fake security executable and returns a store.Store
// using it, with an isolated state directory and service. The returned
// string is the fake Keychain directory for assertions.
func newFakeStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(bin, []byte(fakeSecurity), 0o755); err != nil {
		t.Fatalf("install fake security: %v", err)
	}
	kcDir := t.TempDir()
	t.Setenv("FAKE_SECURITY_DIR", kcDir)
	s := store.New(store.Config{Dir: t.TempDir(), Service: "envctl-test"})
	s.SecurityBin = bin
	return s, kcDir
}

// The rest of a line that is too long for the Keychain tool would run as a command of its own.
func TestStoreRefusesWhatIsTooLong(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("VICTIM", "synthetic-victim"); err != nil {
		t.Fatal(err)
	}
	command := `add-generic-password -U -a VICTIM -s envctl-test -w synthetic-attacker`
	first := len(`add-generic-password -a "LONG" -s "envctl-test" -w "`)
	attack := strings.Repeat("x", 4095-first) + command + strings.Repeat(" ", 4095-len(command)) + "end"
	quoted := strings.Repeat(`"`, 2100)
	for label, value := range map[string]string{"an attack": attack, "one that grows in quotes": quoted} {
		err := s.Set("LONG", value)
		if err == nil || !strings.Contains(err.Error(), "LONG") || strings.Contains(err.Error(), "xxx") {
			t.Errorf("%s: %v", label, err)
		}
		if _, err := s.Get("LONG"); err == nil {
			t.Errorf("%s was saved", label)
		}
	}
	if got, err := s.Get("VICTIM"); err != nil || got != "synthetic-victim" {
		t.Error("a long value changed another key")
	}
	if changes, _ := s.ValueChanges(); !changes["LONG"].IsZero() {
		t.Error("a value that was not saved counts as a change")
	}
	longest := strings.Repeat("x", 4095-first-len(`" -U`))
	if err := s.Set("LONG", longest); err != nil {
		t.Errorf("the longest value that fits: %v", err)
	}
	if err := s.Set("LONG", longest+"x"); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Error("one character more was saved")
	}
	// restore and a rollback go straight to the tool.
	lock, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	for refusal, value := range map[string]string{"too long": longest + "x", "more than one line": "first\nadd-generic-password -U -a VICTIM -s envctl-test -w synthetic-attacker"} {
		if err := s.AddLocked(lock, "LONG", value); err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("a value of %d characters reached the tool: %v", len(value), err)
		}
	}
	if got, _ := s.GetLocked("VICTIM"); got != "synthetic-victim" {
		t.Error("a second command changed another key")
	}
	if got, _ := s.GetLocked("LONG"); got != longest {
		t.Error("the longest value came back changed")
	}
}

func TestStoreSetGetRoundTrip(t *testing.T) {
	s, _ := newFakeStore(t)
	value := `sp ace$doller` + "`tick`" + `\back"dq'sq!bang(paren)~tilde`
	if err := s.Set("ZEBRA", value); err != nil {
		t.Fatalf("Set ZEBRA: %v", err)
	}
	if err := s.Set("ALPHA", "second-synthetic-value"); err != nil {
		t.Fatalf("Set ALPHA: %v", err)
	}
	got, err := s.Get("ZEBRA")
	if err != nil {
		t.Fatalf("Get ZEBRA: %v", err)
	}
	if got != value {
		t.Fatal("round-trip mismatch: stored value does not byte-compare")
	}
	data, err := os.ReadFile(filepath.Join(s.Dir, "names"))
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	if want := "envctl-index v1\nALPHA export\nZEBRA export\n"; string(data) != want {
		t.Errorf("index = %q, want %q", data, want)
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("Names: %v", err)
	}
	if len(names) != 2 || names[0] != "ALPHA" || names[1] != "ZEBRA" {
		t.Errorf("Names = %v, want [ALPHA ZEBRA]", names)
	}
}

func TestStoreSetReplacesValue(t *testing.T) {
	s, kcDir := newFakeStore(t)
	if err := s.Set("REPLACE_ME", "first-synthetic-value"); err != nil {
		t.Fatalf("Set first: %v", err)
	}
	if err := s.Set("REPLACE_ME", "updated-synthetic-value"); err != nil {
		t.Fatalf("Set replacement: %v", err)
	}
	got, err := s.Get("REPLACE_ME")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "updated-synthetic-value" {
		t.Fatal("replacement did not take: stored value is not the updated one")
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("Names: %v", err)
	}
	if len(names) != 1 || names[0] != "REPLACE_ME" {
		t.Errorf("Names = %v, want one [REPLACE_ME] entry", names)
	}
	items, err := os.ReadDir(filepath.Join(kcDir, "envctl-test"))
	if err != nil {
		t.Fatalf("read fake Keychain: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("fake Keychain holds %d items, want exactly 1 (no duplicate)", len(items))
	}
}

func TestStoreGetMissingIsNotFound(t *testing.T) {
	s, _ := newFakeStore(t)
	_, err := s.Get("NEVER_SET")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Get on a missing item = %v, want store.ErrNotFound (export warns and skips, A7)", err)
	}
	var ce *exit.Error
	if errors.As(err, &ce) {
		t.Errorf("missing item must not be a system failure, got exit-mapped %v", ce)
	}
}

func TestStoreGetSystemFailureIsExit2(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("WILL_FAIL", "synthetic-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
	_, err := s.Get("WILL_FAIL")
	if errors.Is(err, store.ErrNotFound) {
		t.Fatalf("system failure misreported as missing item: %v", err)
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitSystem {
		t.Errorf("exit code = %d, want %d (system failure, Decision 8)", ce.Code, exitSystem)
	}
	if !strings.Contains(ce.Message, "WILL_FAIL") {
		t.Errorf("error must name the credential, got %q", ce.Message)
	}
}

func TestStoreNamesEmptyState(t *testing.T) {
	s, _ := newFakeStore(t)
	names, err := s.Names()
	if err != nil {
		t.Fatalf("Names on empty state: %v", err)
	}
	if len(names) != 0 {
		t.Errorf("Names = %v, want empty", names)
	}
}

func TestStoreIndexReadsAndMigratesLegacy(t *testing.T) {
	s, _ := newFakeStore(t)
	path := s.NamesPath()
	const legacy = "ZEBRA\nALPHA\n"
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	names, err := s.Names()
	if err != nil || !slices.Equal(names, []string{"ALPHA", "ZEBRA"}) {
		t.Fatalf("legacy read = %v, %v; want sorted names", names, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != legacy {
		t.Fatalf("read modified legacy index: %v", err)
	}
	if err := s.Set("MIDDLE", "synthetic-migration-value"); err != nil {
		t.Fatal(err)
	}
	const want = "envctl-index v1\nALPHA export\nMIDDLE export\nZEBRA export\n"
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("first write did not produce a sorted v1 index: %v", err)
	}
}

func TestStoreIndexRejectsBadRecordsBeforeWriting(t *testing.T) {
	for _, tc := range []struct{ label, content string }{
		{"duplicate legacy", "ALPHA\n\n"},
		{"duplicate policy", "envctl-index v1\nALPHA hidden\nALPHA export\n"},
		{"invalid name", "envctl-index v1\nBAD-NAME hidden\n"},
		{"malformed policy", "envctl-index v1\nALPHA unknown\n"},
		{"unknown version", "envctl-index v2\nALPHA export\n"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			path := s.NamesPath()
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Names(); err == nil {
				t.Error("malformed index accepted")
			}
			if err := s.Set("NEW_CRED", "synthetic-refusal-value"); err == nil {
				t.Error("write proceeded with a malformed index")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != tc.content {
				t.Error("write modified the malformed index")
			}
			if _, err := s.Get("NEW_CRED"); !errors.Is(err, store.ErrNotFound) {
				t.Error("write left a Keychain item despite the malformed index")
			}
		})
	}
}

func TestStoreSetValidationWritesNothing(t *testing.T) {
	s, kcDir := newFakeStore(t)
	cases := map[string]struct {
		name  string
		value string
	}{
		"invalid name":  {"bad-name", "fine-synthetic-value"},
		"empty value":   {"GOOD_NAME", ""},
		"newline value": {"GOOD_NAME", "two\nlines"},
	}
	for label, tc := range cases {
		err := s.Set(tc.name, tc.value)
		if err == nil {
			t.Errorf("%s: Set succeeded, want validation failure", label)
			continue
		}
		var ce *exit.Error
		if !errors.As(err, &ce) {
			t.Errorf("%s: error is %T, want *exit.Error", label, err)
		} else if ce.Code != exitUsage {
			t.Errorf("%s: exit code = %d, want %d (validation, Decision 8)", label, ce.Code, exitUsage)
		}
	}
	items, err := os.ReadDir(filepath.Join(kcDir, "envctl-test"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read fake Keychain: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("fake Keychain holds %d items, want 0: invalid input must not write (A3)", len(items))
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "names")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("names index exists after invalid input: invalid input must not write (A3)")
	}
}

func TestStoreSetValueNeverInError(t *testing.T) {
	s, _ := newFakeStore(t)
	value := "unique-synthetic-marker-value"
	err := s.Set("GOOD_NAME", value+"\n")
	if err == nil {
		t.Fatal("expected validation failure")
	}
	if strings.Contains(err.Error(), value) {
		t.Errorf("error must never contain the value, got %q", err.Error())
	}
}

func TestStoreSetReadBackMismatchFails(t *testing.T) {
	s, _ := newFakeStore(t)
	t.Setenv("FAKE_SECURITY_MANGLE_ADD", "1")
	value := "readback-synthetic-value"
	err := s.Set("MANGLED", value)
	if err == nil {
		t.Fatal("Set succeeded with a corrupted store, want read-back failure (write not trusted)")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitSystem {
		t.Errorf("exit code = %d, want %d (system failure)", ce.Code, exitSystem)
	}
	if !strings.Contains(ce.Message, "MANGLED") {
		t.Errorf("error must name the credential, got %q", ce.Message)
	}
	if strings.Contains(ce.Message, value) {
		t.Errorf("error must never contain the value, got %q", ce.Message)
	}
	names, nerr := s.Names()
	if nerr != nil {
		t.Fatalf("Names: %v", nerr)
	}
	if len(names) != 0 {
		t.Errorf("Names = %v, want empty: an untrusted write must not reach the index (A4)", names)
	}
	if _, err := s.Get("MANGLED"); !errors.Is(err, store.ErrNotFound) {
		t.Error("the unverified new item survived rollback")
	}
}

func TestStoreSetReadBackFailureRestoresValue(t *testing.T) {
	s, _ := newFakeStore(t)
	const name, original = "RESTORE_ME", "original-synthetic-value"
	if err := s.Set(name, original); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_FAIL_READBACK", "1")
	err := s.Set(name, "replacement-synthetic-value")
	if err == nil || !strings.Contains(err.Error(), "previous Keychain value was restored") {
		t.Fatalf("expected read-back failure with successful rollback, got %v", err)
	}
	if value, err := s.Get(name); err != nil || value != original {
		t.Fatal("rollback did not restore the original value")
	}
}

func TestStoreSetReadBackRollbackFailureReportsDisagreement(t *testing.T) {
	s, _ := newFakeStore(t)
	t.Setenv("FAKE_SECURITY_MANGLE_ADD", "1")
	t.Setenv("FAKE_SECURITY_EXIT_DELETE", "1")
	err := s.Set("STRANDED", "synthetic-untrusted-value")
	if err == nil || !strings.Contains(err.Error(), "might disagree") {
		t.Fatalf("expected a possible-disagreement error, got %v", err)
	}
}

func TestStoreSetReadBackChecksThatRollbackDeletedNewItem(t *testing.T) {
	s, _ := newFakeStore(t)
	t.Setenv("FAKE_SECURITY_MANGLE_ADD", "1")
	t.Setenv("FAKE_SECURITY_SKIP_DELETE", "1")
	err := s.Set("STRANDED", "synthetic-untrusted-value")
	if err == nil || !strings.Contains(err.Error(), "might disagree") {
		t.Fatalf("expected failed rollback verification, got %v", err)
	}
}

// blockIndex makes the fake Keychain obstruct index replacement after a
// successful write, leaving the initial index read available.
func blockIndex(t *testing.T, s *store.Store) {
	t.Helper()
	t.Setenv("FAKE_SECURITY_BLOCK_INDEX", s.NamesPath())
}

func TestStoreSetIndexFailureRemovesNewItem(t *testing.T) {
	s, _ := newFakeStore(t)
	blockIndex(t, s)
	err := s.Set("NEW_CRED", "index-failure-synthetic-value")
	if err == nil {
		t.Fatal("Set reported success though the index update failed (false success, A4)")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitSystem {
		t.Errorf("exit code = %d, want %d (system failure)", ce.Code, exitSystem)
	}
	if !strings.Contains(ce.Message, "NEW_CRED") {
		t.Errorf("error must name the credential, got %q", ce.Message)
	}
	if _, gerr := s.Get("NEW_CRED"); !errors.Is(gerr, store.ErrNotFound) {
		t.Errorf("Keychain item survived the failed Set: restore should have removed it, got %v", gerr)
	}
	if !strings.Contains(ce.Message, "removed") {
		t.Errorf("error must report the restore outcome, got %q", ce.Message)
	}
}

func TestStoreSetIndexFailureRestoresPreviousValue(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("EXISTING", "original-synthetic-value"); err != nil {
		t.Fatalf("Set original: %v", err)
	}
	blockIndex(t, s)
	err := s.Set("EXISTING", "overwrite-synthetic-value")
	if err == nil {
		t.Fatal("Set reported success though the index update failed (false success, A4)")
	}
	got, gerr := s.Get("EXISTING")
	if gerr != nil {
		t.Fatalf("Get after restore: %v", gerr)
	}
	if got != "original-synthetic-value" {
		t.Error("Keychain was not restored to the previous value after the index failure")
	}
	if !strings.Contains(err.Error(), "restored") {
		t.Errorf("error must report the restore outcome, got %q", err.Error())
	}
}

func TestStoreSetIndexFailureRestoreFailureReportsDisagreement(t *testing.T) {
	s, _ := newFakeStore(t)
	blockIndex(t, s)
	t.Setenv("FAKE_SECURITY_EXIT_DELETE", "1")
	err := s.Set("STRANDED", "stranded-synthetic-value")
	if err == nil {
		t.Fatal("Set reported success though the index update failed (false success, A4)")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitSystem {
		t.Errorf("exit code = %d, want %d (system failure)", ce.Code, exitSystem)
	}
	if !strings.Contains(ce.Message, "STRANDED") {
		t.Errorf("error must name the credential, got %q", ce.Message)
	}
	if !strings.Contains(ce.Message, "might disagree") {
		t.Errorf("error must report that the Keychain and the index might disagree, got %q", ce.Message)
	}
}

func TestStoreLockOldReleaseDoesNotUnlockNewOwner(t *testing.T) {
	s, _ := newFakeStore(t)
	releaseOld, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	releaseOld.Close()
	releaseCurrent, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseCurrent.Close()
	releaseOld.Close()

	acquired := make(chan error, 1)
	go func() {
		release, err := s.LockIndex(syscall.LOCK_EX)
		if err == nil {
			release.Close()
		}
		acquired <- err
	}()
	select {
	case err := <-acquired:
		t.Fatalf("contender returned while the current owner held the lock: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	releaseCurrent.Close()
	if err := <-acquired; err != nil {
		t.Fatal(err)
	}
}

func TestStoreLockCredentialReadWaitsForWriter(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "ROTATING"
	if err := s.Set(name, "verified-synthetic-value"); err != nil {
		t.Fatal(err)
	}
	release, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	defer release.Close()
	read := make(chan error, 1)
	go func() {
		_, err := s.Get(name)
		read <- err
	}()
	select {
	case err := <-read:
		t.Fatalf("credential read completed while a writer held the lock: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	release.Close()
	if err := <-read; err != nil {
		t.Fatal(err)
	}
}

func TestStoreLockOwnerHelper(t *testing.T) {
	dir := os.Getenv("ENVCTL_TEST_LOCK_OWNER_DIR")
	if dir == "" {
		return
	}
	s := store.Store{Dir: dir}
	if bin := os.Getenv("ENVCTL_TEST_LOCK_OWNER_SECURITY"); bin != "" {
		s.Service = "envctl-test"
		s.SecurityBin = bin
		if err := s.Set("IN_FLIGHT", "pending-synthetic-value"); err != nil {
			t.Fatal(err)
		}
		return
	}
	release, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	defer release.Close()
	fmt.Println("locked")
	time.Sleep(15 * time.Second)
}

func TestStoreLockCoversInFlightMutationAfterOwnerDeath(t *testing.T) {
	s, kcDir := newFakeStore(t)
	ready := filepath.Join(kcDir, "mutation-ready")
	resume := filepath.Join(kcDir, "mutation-release")
	defer os.WriteFile(resume, nil, 0o600)
	owner := exec.Command(os.Args[0], "-test.run=^TestStoreLockOwnerHelper$")
	owner.Env = append(os.Environ(), "ENVCTL_TEST_LOCK_OWNER_DIR="+s.Dir,
		"ENVCTL_TEST_LOCK_OWNER_SECURITY="+s.SecurityBin, "FAKE_SECURITY_PAUSE_ADD=1")
	if err := owner.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if owner.ProcessState == nil {
			owner.Process.Kill()
			owner.Wait()
		}
	}()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the synthetic Keychain mutation did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := owner.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	owner.Wait()
	transferred := make(chan error, 1)
	go func() {
		release, err := s.LockIndex(syscall.LOCK_EX)
		if err == nil {
			release.Close()
		}
		transferred <- err
	}()
	select {
	case err := <-transferred:
		t.Fatalf("the lock was released while a child mutation remained in flight: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	if err := os.WriteFile(resume, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := <-transferred; err != nil {
		t.Fatalf("the lock did not release after the mutation ended: %v", err)
	}
}

func TestStoreLockRecoversAfterOwnerDies(t *testing.T) {
	s, _ := newFakeStore(t)
	owner := exec.Command(os.Args[0], "-test.run=^TestStoreLockOwnerHelper$")
	owner.Env = append(os.Environ(), "ENVCTL_TEST_LOCK_OWNER_DIR="+s.Dir)
	stdout, err := owner.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(stdout).ReadString('\n')
	killErr := owner.Process.Kill()
	owner.Wait()
	if err != nil || line != "locked\n" || killErr != nil {
		t.Fatalf("lock owner did not establish and end ownership: %v, %v", err, killErr)
	}
	release, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatalf("cannot obtain lock after owner death: %v", err)
	}
	release.Close()
}

func TestStoreConcurrentWrites(t *testing.T) {
	s, kcDir := newFakeStore(t)
	const n = 12
	start := make(chan struct{})
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			name := fmt.Sprintf("CC_%02d", i+1)
			errs[i] = s.Set(name, fmt.Sprintf("cc-val-%02d", i+1))
		}()
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent Set %d: %v", i+1, err)
		}
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("Names: %v", err)
	}
	if len(names) != n {
		t.Fatalf("index holds %d names, want all %d (concurrency loss, A8)", len(names), n)
	}
	if !slices.IsSorted(names) {
		t.Errorf("index is not sorted: %v", names)
	}
	items, err := os.ReadDir(filepath.Join(kcDir, "envctl-test"))
	if err != nil {
		t.Fatalf("read fake Keychain: %v", err)
	}
	if len(items) != n {
		t.Fatalf("fake Keychain holds %d items, want all %d (concurrency loss, A8)", len(items), n)
	}
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("CC_%02d", i+1)
		got, err := s.Get(name)
		if err != nil {
			t.Fatalf("Get %s: %v", name, err)
		}
		if got != fmt.Sprintf("cc-val-%02d", i+1) {
			t.Errorf("%s: stored value does not byte-compare after concurrent writes", name)
		}
	}
}

func TestStoreFileModes(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("MODES", "modes-synthetic-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	dirInfo, err := os.Stat(s.Dir)
	if err != nil {
		t.Fatalf("stat state directory: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Errorf("state directory mode = %04o, want 0700 (Decision 5)", got)
	}
	indexInfo, err := os.Stat(filepath.Join(s.Dir, "names"))
	if err != nil {
		t.Fatalf("stat names index: %v", err)
	}
	if got := indexInfo.Mode().Perm(); got != 0o600 {
		t.Errorf("names index mode = %04o, want 0600 (Decision 5)", got)
	}
	lockInfo, err := os.Stat(filepath.Join(s.Dir, ".index-lock"))
	if err != nil || lockInfo.Mode().Perm() != 0o600 {
		t.Errorf("persistent lock file must have mode 0600: %v", err)
	}
}

func TestStoreSetWriteFailureNamesCredential(t *testing.T) {
	s, _ := newFakeStore(t)
	t.Setenv("FAKE_SECURITY_EXIT_ADD", "1")
	err := s.Set("WRITE_FAIL", "write-failure-synthetic-value")
	if err == nil {
		t.Fatal("Set reported success though the Keychain write failed (false success, A4)")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitSystem {
		t.Errorf("exit code = %d, want %d (system failure)", ce.Code, exitSystem)
	}
	if !strings.Contains(ce.Message, "WRITE_FAIL") {
		t.Errorf("error must name the credential, got %q", ce.Message)
	}
	names, nerr := s.Names()
	if nerr != nil {
		t.Fatalf("Names: %v", nerr)
	}
	if len(names) != 0 {
		t.Errorf("Names = %v, want empty: a failed write must not reach the index (A4)", names)
	}
}

// A sandbox lets an agent read the user's files and write only its project. Reads must work there, and
// leave nothing behind anywhere.
func TestReadsWorkInAFolderThatCannotBeWritten(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(s.Dir, ".index-lock")); err != nil {
		t.Fatal(err)
	}
	folder := func() string {
		info, err := os.Stat(s.Dir)
		if err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(s.Dir)
		if err != nil {
			t.Fatal(err)
		}
		listing := info.Mode().String()
		for _, entry := range entries {
			listing += " " + entry.Name()
		}
		return listing
	}
	t.Cleanup(func() { os.Chmod(s.Dir, 0o700) })
	for _, lock := range []string{"absent", "present"} {
		if lock == "present" {
			if err := os.WriteFile(filepath.Join(s.Dir, ".index-lock"), nil, 0o400); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chmod(s.Dir, 0o500); err != nil {
			t.Fatal(err)
		}
		before := folder()
		for _, args := range [][]string{{"list"}, {"export"}, {"run", "--", "/bin/echo", "ran"}, {"doctor"}, {"manifest"}} {
			code, stdout, stderr := runStoreCapture(s, args...)
			if (code != exitOK && args[0] != "doctor") || strings.Contains(stderr, "envctl:") || stdout == "" {
				t.Errorf("%s with the lock %s: exit %d, stdout %q, stderr %q", args[0], lock, code, stdout, stderr)
			}
			if after := folder(); after != before {
				t.Errorf("%s with the lock %s changed the folder from %q to %q", args[0], lock, before, after)
			}
		}
		if err := os.Chmod(s.Dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
}

// Others could plant names in a folder left open to them. A read closes it, and doctor, which repairs nothing,
// leaves it.
func TestReadSecuresALooseFolder(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want os.FileMode
	}{{[]string{"doctor"}, 0o777}, {[]string{"export"}, 0o700}, {[]string{"run", "--", "/usr/bin/true"}, 0o700}} {
		if err := os.Chmod(s.Dir, 0o777); err != nil {
			t.Fatal(err)
		}
		runStoreCapture(s, tc.args...)
		if info, err := os.Stat(s.Dir); err != nil || info.Mode().Perm() != tc.want {
			t.Errorf("after %s the folder has mode %v, want %v", tc.args[0], info.Mode().Perm(), tc.want)
		}
	}
}

func TestReadsCreateNoFolder(t *testing.T) {
	s, _ := newFakeStore(t)
	s.Dir = filepath.Join(t.TempDir(), "absent")
	for _, args := range [][]string{{"list"}, {"export"}, {"run", "--only", "ALPHA", "--", "/bin/echo", "ran"}, {"doctor"}} {
		runStoreCapture(s, args...)
		if _, err := os.Stat(s.Dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s created envctl's folder", args[0])
		}
	}
	s.Get("ALPHA")
	if _, err := os.Stat(s.Dir); !errors.Is(err, os.ErrNotExist) {
		t.Error("reading one key created envctl's folder")
	}
}

func TestReadWaitsForAWriteInProgress(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	writer, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	read := make(chan error, 1)
	go func() {
		_, err := s.Get("ALPHA")
		read <- err
	}()
	select {
	case <-read:
		t.Error("a read did not wait for the write in progress")
	case <-time.After(200 * time.Millisecond):
	}
	writer.Close()
	if err := <-read; err != nil {
		t.Error(err)
	}
}

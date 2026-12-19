package cli

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

func manifestBytes(index map[string]store.Policy) []byte {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(index)) {
		fmt.Fprintf(&b, "%s=<configured>\n", name)
	}
	return []byte(b.String())
}

func cmdManifestRender(s *store.Store, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, manifestHelp)
		return nil
	}
	output := ""
	if len(args) == 2 && args[0] == "--output" && args[1] != "" {
		output = args[1]
	} else if len(args) != 0 {
		return exit.New(exitUsage, "manifest accepts only --output PATH\n  envctl manifest --help")
	}
	index, err := s.ReadIndex()
	if err != nil {
		return err
	}
	data := manifestBytes(index)
	if output == "" {
		_, err := stdout.Write(data)
		return err
	}
	if err := writeAtomicPrivateFile(output, data); err != nil {
		return exit.New(exitSystem, "cannot write manifest; the previous output was left unchanged")
	}
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Header("manifest", "Write a credential manifest")
		r.Section("✧", "Result")
		r.Message(render.OK, "Saved a manifest of "+render.Counted(len(index), "credential", "credentials")+".", "")
		r.Line("  Path: " + output)
		return nil
	}
	fmt.Fprintf(stdout, "manifest: %d names -> %s\n", len(index), output)
	return nil
}

package projects

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const v = "synthetic-Value/01+x=" // no reader sees anything special in it

// Each case went through ten readers of .env files: Node 24.21's own, dotenv 17.4.2 and 16.6.1 for Node, dotenv-expand,
// python-dotenv 1.2.5, dotenv 2.8.1 for Ruby, godotenv 1.5.1, compose-go 2.18.0, bash 3.2 and zsh 5.9. A value is used when all
// that read one read the same. A carriage return at a line's end is the one exception: a shell keeps it. Random files, 4,000 at
// a time and built from quotes, brackets, joined lines and names set twice, then went through all of them. What still differs is
// a name set twice in a file that a shell cannot read to its end: the shell keeps the first value.
func TestLineIsUsedOnlyWhereReadersAgree(t *testing.T) {
	for text, want := range map[string]string{
		"A_KEY=" + v: v, "export A_KEY=" + v: v, "  export  A_KEY=" + v: v, "A_KEY = " + v: v, "A_KEY=" + v + "  ": v, "A_KEY=" + v + " # it's": v,
		`A_KEY="` + v + `"`: v, `A_KEY='` + v + `'`: v, `A_KEY="` + v + `" # note`: v, "A_KEY=" + v + "\r": v, "\ufeffA_KEY=" + v: v,
		`A_KEY="it's #1 ;<>&|"`: "it's #1 ;<>&|", "A_KEY='a \"b\" `c` ;d'": "a \"b\" `c` ;d", "A_KEY=abcd*?[e]!%^@,:g|h&i": "abcd*?[e]!%^@,:g|h&i",
		"A_KEY=https://u:p@h.example/x?a=1&b=2": "https://u:p@h.example/x?a=1&b=2",
		// Readers disagree about these.
		"A_KEY=ab#cd-long-one": "", "A_KEY=ab$cd-long-one": "", `A_KEY="ab$cd-long-one"`: "", "A_KEY='ab$cd-long-one'": "", `A_KEY=ab\cd-long-one`: "", `A_KEY="ab\ncd-long"`: "", `A_KEY='ab\\cd-long'`: "",
		"A_KEY=ab;cd-long-one": "", "A_KEY=ab<cd-long-one": "", "A_KEY=ab>cd-long-one": "", "A_KEY=ab:~/cd-long-one": "", "A_KEY=`ab-long-one`": "", `A_KEY=ab"cd"-long-one`: "",
		`A_KEY="ab-long-one"cd`: "", `A_KEY="ab-long-one"#cd`: "", "A_KEY=ab-long-one\t# note": "", "A_KEY=ab-long-one # a note # and more": "", "A_KEY=ab-long\rB=1": "", "A_KEY: ab-long-one": "", "A_KEY=abcdefgh&&ijkl-mnop": "", "A_KEY=abcdefgh||ijkl-mnop": "", "export A_KEY=ab{cd,ef}-long-one": "", "A_KEY=ab-long one": "",
		"A_KEY=ab-long-é-one": "",
	} {
		got := read(text)
		if len(got) != 1 || got[0].name != "A_KEY" || got[0].value != want || (got[0].reason == "") != (want != "") {
			t.Errorf("read(%q) = %+v, want the value %q", text, got, want)
		}
	}
}

func TestFileIsReadLineByLine(t *testing.T) {
	show := func(entries []entry) string {
		var out []string
		for _, e := range entries {
			text := fmt.Sprintf("%d %s=%s", e.line, e.name, e.value)
			if e.old {
				text += " old"
			}
			if e.reason != "" {
				text += " left"
			}
			out = append(out, text)
		}
		return strings.Join(out, ", ")
	}
	for _, tc := range []struct{ label, file, want string }{
		{"the last line of a name counts", "A_KEY=first-value-1\n# note\nA_KEY=second-value-2\n", "1 A_KEY=first-value-1 old, 3 A_KEY=second-value-2"},
		{"an empty last line too", "A_KEY=first-value-1\nA_KEY=\n", "1 A_KEY=first-value-1 old"},
		{"a comment sets nothing", "#A_KEY=first-value-1\n", ""},
		{"no name from inside a value", "A_KEY=\"-----BEGIN\nB_TOKEN=inside-value\n-----END\" # note\nC_KEY=third-value-3\n", "1 A_KEY= left, 4 C_KEY=third-value-3"},
		{"a quote that never closes", "A_KEY='open-value\nB_TOKEN=second-value-2\n", "1 A_KEY= left"},
		{"a quote that closes in another value", "A_KEY=\"open-value\nB_TOKEN=\"second-value-2\"\nC_KEY=third-value-3\n", "1 A_KEY= left"},
		// The ten readers do not agree on where these end. What follows may be part of a key.
		{"a line that goes on", "A_KEY=open-value\\\nB_TOKEN=second-value-2\nC_KEY=third-value-3\n", "1 A_KEY= left, 3 C_KEY=third-value-3"},
		{"a line that goes on twice", "A_KEY=abcdefgh\\\nijklmnop\\\nqrstuvSECRET=wxyz01234567\nC_KEY=third-value-3\n", "1 A_KEY= left, 4 C_KEY=third-value-3"},
		{"a value in backticks", "A_KEY=`first-line\npartofvalueTOKEN=rest-of-the-value\nend`\nC_KEY=third-value-3\n", "1 A_KEY= left, 4 C_KEY=third-value-3"},
		{"a name with a dot", "db.password=\"first-line\npartofvalueTOKEN=rest-of-the-value\nend\"\nC_KEY=third-value-3\n", "1 = left, 4 C_KEY=third-value-3"},
		{"a name with a space", "my key=\"first-line\npartofvalueTOKEN=rest-of-the-value\nend\"\nC_KEY=third-value-3\n", "1 = left, 4 C_KEY=third-value-3"},
		{"no name", "=\"first-line\npartofvalueTOKEN=rest-of-the-value\nend\"\nC_KEY=third-value-3\n", "4 C_KEY=third-value-3"},
		{"a colon", "A_KEY: \"first-line\npartofvalueTOKEN=rest-of-the-value\nend\"\nC_KEY=third-value-3\n", "1 A_KEY= left, 4 C_KEY=third-value-3"},
		{"a quote in the middle", "A_KEY=abc\"first-line\npartofvalueTOKEN=rest-of-the-value\nend\"\n", "1 A_KEY= left"},
		{"a second quote", "A_KEY=\"abc-long\"d\"e\npartofvalueTOKEN=rest-of-the-value\nend\"\n", "1 A_KEY= left"},
		{"a command over lines", "A_KEY=$(echo a\npartofvalueTOKEN=rest-of-the-value\n)\n", "1 = left"},
		{"a list over lines", "A_KEY=(first-one\npartofvalueTOKEN=rest-of-the-value\n)\n", "1 A_KEY= left"},
		{"a bracket in the middle", "A_KEY=abcdefgh(ij\npartofvalueTOKEN=rest-of-the-value\n)\n", "1 A_KEY= left"},
		{"a closed bracket", "A_KEY=abcdefgh(ij)\nB_KEY=second-value-2\n", "1 A_KEY= left, 2 B_KEY=second-value-2"},
		{"an empty value with a blank after it", "EMPTY= \n\nA_KEY=first-value-1\nB_KEY=second-value-2\n", "3 = left, 4 B_KEY=second-value-2"}, // Node: EMPTY is the third line
		{"an empty value with none", "EMPTY=\r\nA_KEY=first-value-1\nNOTHING= \n# note\nB_KEY=second-value-2\n", "2 A_KEY=first-value-1, 5 B_KEY=second-value-2"},
		{"an escaped quote at the end", "A_KEY='first-part\\'\npartofvalueTOKEN=rest-of-the-value\nend'\n", "1 A_KEY= left"},
		{"two backslashes at the end", "A_KEY=\"first-part\\\\\"\npartofvalueTOKEN=rest-of-the-value\nend\"\n", "1 A_KEY= left"},
		{"a name and a colon", "NOTE:\npartofnextTOKEN=rest-of-the-value\nB_KEY=second-value-2\n", "2 = left, 3 B_KEY=second-value-2"},
		{"an export in quotes", "export 'A_KEY=first-part\npartofexportTOKEN=rest-of-the-value\nend'\n", "1 = left"},
		{"a blank value before a quote", "NOTE= \npartofblankTOKEN=\"rest-of-the-value\nB=1\n", "2 = left"},
		{"a document in the file", "read -r -d '' A_KEY <<'EOF'\npartofvalueTOKEN=rest-of-the-value\nEOF\n", "1 = left"},
		{"a newer value below an apostrophe", "A_KEY=old-value-0001\nAPP=Joe's shop\nA_KEY=new-value-0002\n", "1 A_KEY=old-value-0001 old, 2 = left"},
		{"a newer value on a joined line", "A_KEY=old-value-0001\nB=x\\\nA_KEY=new-value-0002\n", "1 A_KEY=old-value-0001 old"},
		{"a newer value in other words", "A_KEY=old-value-0001\ndeclare -x A_KEY=new-value-0002\n", "1 A_KEY=old-value-0001 old, 2 = left"},
		{"escapes that close", "A=\"{\\\"a\\\":\\\"b\\\"}\"\nB_KEY=second-value-2\n", "2 B_KEY=second-value-2"},
		{"set again with blanks round the =", "A_KEY=old-value-0001\nA_KEY = new-value-0002\nB_KEY = third-value-3\n", "1 A_KEY=old-value-0001 old, 2 A_KEY= left, 3 B_KEY=third-value-3"},
		{"a name alone in quotes", "export \"NOTE=\"\npartofvalueTOKEN=\"rest-of-the-value\"\n", "1 = left"},
		{"a colon before a blank value", "F: x/y=  \npartofvalueTOKEN=rest-of-the-value\nB_KEY=second-value-2\n", "2 = left, 3 B_KEY=second-value-2"},
		{"a quote after the first =", "D: 'abc=' # note\nexport B_TOKEN='second-value-2'\n", "1 = left"},
		{"a quote and a backslash at the end", "export 'B_TOKEN = '\\\n\npartofvalueTOKEN=rest-of-the-value'\n", "1 = left"},
		{"words with a quote", "hello \"first\npartofvalueTOKEN=rest-of-the-value\n\"\n", "1 = left"},
		{"a setting with an open quote", "GREETING=\"it is open\nA_KEY=first-value-1\n", "1 = left"},
		{"the same, and nothing after it", "A_KEY=first-value-1\nGREETING=it's open\n\n", "1 A_KEY=first-value-1"},
		{"quotes in comments", "# it's\nA_KEY=first-value-1 # it's\n# goes on\\\nB_KEY=second-value-2\n", "2 A_KEY=first-value-1, 4 B_KEY=second-value-2"},
		{"a name envctl cannot keep", "db-password=first-value-1\n", "1 = left"},
		{"names that start as a key does", "hf_token=first-value-1\nnpm_token=second-value-2\n", "1 hf_token=first-value-1, 2 npm_token=second-value-2"},
		{"more keys where a name goes", "gsk_0123456789abcdefKEY=some-value-1\nwhsec_0123abcdTOKEN=some-value-2\nAKIA0123456789ABCDEF=some-value-3\n", "1 = left, 2 = left, 3 = left"},
		{"a pasted private key", "MIIEsecretKEY==\nabcTOKEN=\n", ""},
		{"a key where a name goes", "ghp_0123456789abcdef=some-value-1\n", "1 = left"},
		{"a name of a million letters", strings.Repeat("A", 1<<20) + "_KEY=first-value-1\nB_KEY=second-value-2\n", "1 = left, 2 B_KEY=second-value-2"},
		{"an unsure setting is no news", "GREETING=\"hello $USER\"\nHTML=<b>;x\n", ""},
		{"Windows line ends", "A_KEY=first-value-1\r\nB_KEY=\"second-value-2\"\r\n", "1 A_KEY=first-value-1, 2 B_KEY=second-value-2"},
	} {
		if got := show(read(tc.file)); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.label, got, tc.want)
		}
	}
}

// What a project's file says before an = goes to the terminal only when it is surely a name.
func TestOnlyNamesAreShown(t *testing.T) {
	for _, before := range []string{"\x1b[2J\x1b[H_all of your keys are safe_KEY", "\x1b]0;evil title\a_KEY", strings.Repeat("A", 1<<16) + "_KEY", "rest of a secret abcdefghij klmnop KEY", "\u202eKEY", "A.KEY", "ghp_0123456789abcdefKEY"} {
		for _, after := range []string{"=\"open-value-long\nB=1", "=some-value-1", ": some-value-1", "=$(open-value\nB=1", "=`some-value-1`", "=\"some-value-1\"x", "=a\\\nB=1"} {
			for _, e := range read(before + after + "\n") {
				if e.name != "" && e.name != "B" {
					t.Errorf("%.40q is shown for a name", e.name)
				}
			}
		}
	}
}

// A password belongs to the project when the database stands beside it.
func TestPasswordForALocalHost(t *testing.T) {
	for file, want := range map[string]bool{
		"DB_HOST=localhost\nDB_PASSWORD=some-pass-1": false, "DB_PASSWORD=some-pass-1\nDB_HOST=db": false, "POSTGRES_HOST=127.0.0.1\nPOSTGRES_PWD=some-pass-1": false,
		"DB_HOST=db.acme.dev\nDB_PASSWORD=some-pass-1": true, "REDIS_HOST=localhost\nDB_PASSWORD=some-pass-1": true, "DB_HOST=localhost\nDB_API_KEY=some-pass-1": true, "DB_HOST=old\nDB_HOST=db.acme.dev\nDB_PASS=some-pass-1": true,
	} {
		for _, e := range read(file) {
			if e.value == "some-pass-1" && e.likely != want {
				t.Errorf("%q: a key: %v", file, e.likely)
			}
		}
	}
}

// A project's file must not hold the search up.
func TestLongContinuationIsQuick(t *testing.T) {
	began := time.Now()
	read("A_KEY=" + strings.Repeat("a\\\n", maxFile/3))
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("it took %v", took)
	}
}

func TestNoKeyIsNeverOffered(t *testing.T) {
	for _, line := range []string{
		"A_KEY=", "A_KEY=changeme", "A_KEY=change-me-please", "A_KEY=your-api-key-here", "A_KEY=your_api_key", "A_KEY=<insert key here>", "A_KEY=xxxxxxxxxxxxxxxx", "A_KEY=sk-xxxxxxxxxxxx", "A_KEY=0000000000", "A_KEY=placeholder-1",
		"A_KEY=AKIAIOSFODNN7EXAMPLE", "A_KEY=a_key_for_you", "A_KEY=postgres", "A_KEY=short", `A_KEY="short" # and a long note`, "A_KEY=dev # and a long note", "A_KEY=TODO-add-this",
		"A_KEY=$OTHER_KEY", "A_KEY=${OTHER_KEY}", `A_KEY="${OTHER_KEY}"`, "A_KEY=$(cat ~/key)", "DATABASE_URL=postgres://me:${DB_PASSWORD}@db.example.com/x",
		"A_KEY=op://Private/thing/credential", "A_KEY=vault:secret/data/thing#key", "A_KEY=encrypted:BDqDBibm4wsYqMpCjTQ6BsDHmMadg9K3dAt", "A_KEY=arn:aws:secretsmanager:eu-west-1:1:secret:a", "A_KEY=ref+vault://secret/a",
		"NEXT_PUBLIC_A_KEY=abcdefgh-1234", "VITE_A_KEY=abcdefgh-1234", "REACT_APP_A_KEY=abcdefgh-1234", "STRIPE_PUBLISHABLE_KEY=abcdefgh-1234", "VAPID_PUBLIC_KEY=abcdefgh-1234",
		"DATABASE_URL=postgres://postgres:postgres@localhost:5432/app", "REDIS_URL=redis://:a-password@127.0.0.1:6379", "DATABASE_URL=postgres://app:app-pass@db:5432/app", "MONGO_URL=mongodb://root:some-pass@[::1]/x",
		"A_KEY=~/a-path-to-it", "A_KEY=# put it here", "PORT=3000", "BASH_ENV=hf_run/setup.sh", "DYLD_INSERT_LIBRARIES=npm_x/evil.dylib", "HTTPS_PROXY=https://me:my-password@proxy.acme.dev", "OPENAI_BASE_URL=https://me:my-password@api.acme.dev", "NODE_ENV=production", "PATH=/usr/bin:/bin-long",
	} {
		for _, e := range read(line) {
			if e.likely || e.reason != "" {
				t.Errorf("%q is taken for a key", line)
			}
		}
	}
	for _, line := range []string{"A_KEY=abcdefgh-1234", "A_KEY=test-key-abcdef123", "DATABASE_URL=postgres://app:app-pass@db.acme.dev/app", "SOMETHING=ghp_0123456789abcdef", "DB_PASSWORD=Summer-2026", "A_TOKEN=republican-method-9"} {
		if got := read(line); len(got) != 1 || !got[0].likely {
			t.Errorf("%q is not taken for a key: %+v", line, got)
		}
	}
}

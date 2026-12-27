// Command keychain stands in for /usr/bin/security with made-up keys, so scripts/play never reaches the real
// Keychain. The keys are in the JSON file named by PLAY_KEYCHAIN. PLAY_FAIL names an action that fails, such as add or
// add:NAME.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"
)

var (
	word    = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"|(\S+)`)
	escaped = regexp.MustCompile(`\\(.)`)
)

func main() {
	path := os.Getenv("PLAY_KEYCHAIN")
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	check(err)
	check(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX))
	data, err := os.ReadFile(path)
	check(err)
	services := map[string]map[string]string{}
	check(json.Unmarshal(data, &services))

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-i" {
		input, err := io.ReadAll(os.Stdin)
		check(err)
		args = nil
		// The real tool takes 4095 characters as one command, and the rest of a longer line as the next.
		if line := strings.TrimSuffix(string(input), "\n"); len(line) > 4095 {
			fmt.Fprintln(os.Stderr, "this line would run as several commands")
			os.Exit(1)
		}
		for _, match := range word.FindAllStringSubmatch(string(input), -1) {
			args = append(args, escaped.ReplaceAllString(match[1], "$1")+match[2])
		}
	}
	if len(args) == 0 {
		os.Exit(2)
	}
	option := func(flag string) string {
		if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
			return args[i+1]
		}
		return ""
	}
	name, service := option("-a"), option("-s")
	_, held := services[service][name]
	verb, _, _ := strings.Cut(args[0], "-")
	if fails := os.Getenv("PLAY_FAIL"); fails == verb || fails == verb+":"+name {
		os.Exit(36)
	}
	if !held && (verb == "find" || verb == "delete") {
		os.Exit(44)
	}
	switch verb {
	case "find":
		fmt.Println(services[service][name])
	case "add":
		if services[service] == nil {
			services[service] = map[string]string{}
		}
		services[service][name] = option("-w")
		save(path, services)
	case "delete":
		delete(services[service], name)
		save(path, services)
	case "dump":
		for service, names := range services {
			for name := range names {
				fmt.Printf("keychain: \"made-up\"\n    \"acct\"<blob>=\"%s\"\n    \"svce\"<blob>=\"%s\"\n", name, service)
			}
		}
	}
}

func save(path string, services map[string]map[string]string) {
	data, err := json.Marshal(services)
	check(err)
	check(os.WriteFile(path, data, 0o600))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

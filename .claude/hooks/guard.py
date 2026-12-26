"""Claude Code runs this before every shell command here. It is generated from docs/irreversibles.md; keep them in step.

It blocks rm, a forced push and printing the environment. It asks the owner before any other push and before a
command that discards uncommitted work. It catches slips, not a command written to get past it; AGENTS.md
governs everything it does not see.
"""

import json
import os
import re
import shlex
import sys

LEADS = {"sudo", "command", "exec", "nohup", "time", "builtin", "xargs", "then", "do", "else", "if", "while", "until", "!", "{"}
SHELLS = {"sh", "bash", "zsh"}
ASSIGNMENT = re.compile(r"\w+\+?=")
HEREDOC = re.compile(r"(<<-?\s*(['\"]?)(\w+)\2[^\n]*\n).*?^\s*\3$", re.S | re.M)

RM = ("deny", "use trash instead of rm")
FORCED = ("deny", "a forced push replaces published history; the owner has to ask for it by name")
PRINTS = ("deny", "this prints the environment, which can hold keys")
PUSH = ("ask", "this publishes commits to GitHub")
DISCARD = ("ask", "this can throw away uncommitted work")


def commands(text):
    """The simple commands in a shell line, each as a list of words."""
    text = HEREDOC.sub(r"\1", text).replace("\\\n", " ")
    lexer = shlex.shlex(text, posix=True, punctuation_chars=";&|()`\n")
    lexer.whitespace = " \t\r"
    lexer.commenters = ""
    lexer.whitespace_split = True
    words = []
    try:
        for token in lexer:
            if token.strip(";&|()`\n"):
                words.append(token)
            else:
                yield words
                words = []
    except ValueError:  # unbalanced quotes: read the rest by its separators alone
        for part in re.split(r"[;&|()`\n]+", text):
            yield part.split()
    yield words


def short(words, letter):
    return any(re.fullmatch(r"-[A-Za-z]+", word) and letter in word for word in words)


def git(words):
    while words and words[0].startswith("-"):
        words = words[2:] if words[0] in ("-C", "-c", "--git-dir", "--work-tree") else words[1:]
    if not words:
        return None
    verb, rest = words[0], words[1:]
    if verb == "push":
        forced = short(rest, "f") or any(w.startswith(("--force", "--mirror", "+")) for w in rest)
        return FORCED if forced else PUSH
    discards = {
        "reset": "--hard" in rest or "--merge" in rest,
        "clean": (short(rest, "f") or "--force" in rest) and not (short(rest, "n") or "--dry-run" in rest),
        "checkout": short(rest, "f") or bool({"--", ".", "--force"} & set(rest)),
        "switch": short(rest, "f") or bool({"--force", "--discard-changes"} & set(rest)),
        "restore": not (short(rest, "S") or "--staged" in rest) or short(rest, "W") or "--worktree" in rest,
        "stash": rest[:1] in (["drop"], ["clear"]),
        "worktree": rest[:1] == ["remove"] and (short(rest, "f") or "--force" in rest),
    }
    return DISCARD if discards.get(verb) else None


def judge(words):
    while words and (words[0] in LEADS or ASSIGNMENT.match(words[0])):
        lead, words = words[0], words[1:]
        while lead in ("sudo", "xargs", "time", "command") and words and words[0].startswith("-"):
            words = words[1:]
    if not words:
        return None
    name, rest = os.path.basename(words[0]), words[1:]
    if name == "env":
        while rest and (rest[0].startswith("-") or ASSIGNMENT.match(rest[0])):
            rest = rest[2:] if rest[0] in ("-u", "-C", "-P") else rest[1:]
        return judge(rest) if rest else PRINTS
    if name == "rm":
        return RM
    if name == "printenv" or (name in ("export", "set") and rest in ([], ["-p"])):
        return PRINTS
    if name == "find":
        ran = [os.path.basename(rest[i + 1]) for i, w in enumerate(rest[:-1]) if w in ("-exec", "-execdir", "-ok")]
        return RM if "rm" in ran or "-delete" in rest else None
    if name in SHELLS:
        for i, word in enumerate(rest[:-1]):
            if re.fullmatch(r"-[a-z]*c", word):
                return verdict(rest[i + 1])
    return git(rest) if name == "git" else None


def verdict(text):
    """The strictest answer for any command in the line."""
    found = [answer for answer in map(judge, commands(text)) if answer]
    return min(found, key=lambda answer: answer[0] != "deny", default=None)


if __name__ == "__main__":
    answer = verdict((json.load(sys.stdin).get("tool_input") or {}).get("command") or "")
    if answer:
        print(json.dumps({"hookSpecificOutput": {
            "hookEventName": "PreToolUse",
            "permissionDecision": answer[0],
            "permissionDecisionReason": f"envctl guard: {answer[1]}",
        }}))

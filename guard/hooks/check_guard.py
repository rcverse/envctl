import json
import os
from pathlib import Path
import re
import sys

REPO = Path(__file__).resolve().parents[2]

# PreToolUse runs before Kimi's permission checks and can only allow or deny.
# Approval-required actions remain governed by AGENTS.md and Kimi permissions.


def block(reason):
    print(f"envctl safety guard: {reason}", file=sys.stderr)
    raise SystemExit(2)


def check_bash(command):
    rules = [
        (r"(?:^|[;&|]\s*)rm(?:\s|$)", "use trash instead of rm"),
        (r"(?:^|[;&|]\s*)(?:env|printenv)(?:\s|$)", "printing the process environment can expose credentials"),
    ]
    for pattern, reason in rules:
        if re.search(pattern, command, re.IGNORECASE):
            block(reason)


def main():
    try:
        payload = json.load(sys.stdin)
    except (json.JSONDecodeError, ValueError):
        return

    cwd = Path(payload.get("cwd") or os.getcwd()).resolve()
    try:
        cwd.relative_to(REPO)
    except ValueError:
        return

    tool_name = payload.get("tool_name") or ""
    tool_input = payload.get("tool_input") or {}
    if tool_name == "Bash":
        check_bash(tool_input.get("command") or "")


if __name__ == "__main__":
    main()

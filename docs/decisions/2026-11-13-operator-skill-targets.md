# Operator skill targets

The bundled operator skill needs one shared installation for agents without silently modifying unrelated agent directories. Default installation writes a real copy at `~/.agents/skills/envctl` and a symlink at `~/.claude/skills/envctl`; selecting Claude alone writes a real copy at its path instead. The shared-copy layout keeps the default targets consistent, while explicit agent selection and separate replacement and confirmation grants preserve the user's control over existing files.

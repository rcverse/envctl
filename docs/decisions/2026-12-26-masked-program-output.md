# Mask a program's output through a second process, and never in a terminal

`envctl run` replaces the keys a program prints, so that they do not reach an agent's session or a log. A second envctl
process reads the output, because a program left running, such as a dev server, still writes after `run` has returned:
waiting for it would block the caller, and closing its output would stop it. Each stream is masked unless it is a terminal, because
people need their colours, prompts and progress bars, and agents normally read through pipes.

## Consequences

- An agent that runs envctl in a terminal of its own sees keys unmasked. envctl cannot tell it from a person.
- The program writes into a socket pair with room for 8 MB. A pipe takes 64 KB, and Node drops the rest of its output when a
  program calls `process.exit()`.
- A program that moves back and forth in its output file needs `--raw-output`, because masking reads the output in order.
- The end of an unfinished line can arrive late, while it could still be the start of a key.

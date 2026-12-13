# Memory-only entry transport

Fresh-terminal entry must return a value to the waiting envctl process without exposing it to the
caller or writing it to disk. Entry uses a private Unix socket in a 0700 temporary workspace and
removes the workspace on every resolution path. A regular-file handoff was rejected because it
creates a plaintext at-rest interval, while a socket preserves the custody boundary with bounded
waiting and no persisted value.

# envctl stays a command-line tool

A lock that macOS itself enforces, such as Touch ID before a saved key is read, needs a signed, app-like bundle. The owner ruled that envctl stays a command-line tool and
does not become a signed app, now or later: it installs in one line, builds from source and does its work where agents and scripts run. The price is that envctl cannot stop an agent that may run any
command, so every public page says that such an agent can get any saved key and that nothing asks first.

envctl also adds no optional question before a key is used. An agent can go round it through `security`, people who meet it often approve without
reading, and it would look like the lock that envctl cannot offer. A restricted key or a spending limit at the service works however the key is used.

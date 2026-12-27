# `set` asks for the key in the terminal it was started in

A key used to be typed only in a window that envctl opens, because that window is always the user's. `set` asks in its own terminal, because people
start it themselves and the second window gave the key a wrong place to go. `ask` keeps the window for agents, and no option chooses between the two:
the command is the choice.

## Consequences

envctl cannot tell a person's terminal from one that an agent controls. An agent that runs `set` in such a terminal gets the question there, and a key
typed into it passes through the agent's hands. The skill sends agents to `ask`, and the security guide tells people to refuse the questions of a
`set` they did not start.

package render

func (r Renderer) CredentialList(names []string, isCommand func(string) bool) {
	if len(names) == 0 {
		r.Header("list", "No stored credentials")
		r.Message(Info, "Add a credential with: envctl set NAME", "")
		return
	}
	r.Header("list", Counted(len(names), "stored credential", "stored credentials"))

	var shell, command []string
	for _, name := range names {
		if isCommand(name) {
			command = append(command, name)
		} else {
			shell = append(shell, name)
		}
	}

	if len(shell) > 0 {
		r.Section("◇", "Shell")
		for _, name := range shell {
			r.Line("  " + name)
		}
	}
	if len(command) > 0 {
		if len(shell) > 0 {
			r.Rule()
		}
		r.Section("◇", "Command")
		for _, name := range command {
			r.Line("  " + name)
		}
	}
}

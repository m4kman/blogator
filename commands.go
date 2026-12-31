package main

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.handlers[cmd.name](s, cmd)
	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

func getCommands() map[string]func(*state, command) error {
	cmds := map[string]func(*state, command) error{
		"login":    handleLogin,
		"register": handleRegister,
		"reset":    handleReset,
		"users":    handleUsers,
	}

	return cmds
}

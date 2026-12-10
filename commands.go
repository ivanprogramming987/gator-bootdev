package main

type command struct {
	name string
	args []string
}

type commands struct {
	cmds map[string]func(*state, command)error
}

func (c *commands) run(s *state, cmd command) error {
	commandToRun := c.cmds[cmd.name]

	err := commandToRun(s, cmd)
	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}

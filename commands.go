package main

import "fmt"

type CommandHandler func(*State, Command) error

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	commands map[string]CommandHandler
}

func (c *Commands) Run(state *State, cmd Command) error {
	fn, ok := c.commands[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command %q. try help for a list of commands", cmd.Name)
	}
	return fn(state, cmd)
}

func (c *Commands) Register(name string, fn CommandHandler) {
	c.commands[name] = fn
}

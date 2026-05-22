package cobra

import (
	"errors"
	"flag"
	"io"
	"os"
)

type Command struct {
	Use   string
	Short string
	RunE  func(*Command, []string) error

	SilenceUsage  bool
	SilenceErrors bool

	args []string
	out  io.Writer
	err  io.Writer
	fs   *flag.FlagSet
	sub  []*Command
}

func (c *Command) Flags() *flag.FlagSet {
	if c.fs == nil {
		c.fs = flag.NewFlagSet(c.Use, flag.ContinueOnError)
		c.fs.SetOutput(io.Discard)
	}
	return c.fs
}

func (c *Command) AddCommand(cmds ...*Command) {
	c.sub = append(c.sub, cmds...)
}

func (c *Command) SetArgs(a []string) {
	c.args = append([]string(nil), a...)
}

func (c *Command) SetOut(w io.Writer) {
	c.out = w
}

func (c *Command) SetErr(w io.Writer) {
	c.err = w
}

func (c *Command) Execute() error {
	args := c.args
	if args == nil {
		args = os.Args[1:]
	}
	return c.exec(args)
}

func (c *Command) exec(args []string) error {
	if len(args) > 0 {
		for _, sc := range c.sub {
			if sc != nil && sc.Use == args[0] {
				return sc.exec(args[1:])
			}
		}
	}

	if c.fs != nil {
		c.fs.SetOutput(io.Discard)
		if err := c.fs.Parse(args); err != nil {
			return err
		}
		args = c.fs.Args()
	}

	if c.RunE != nil {
		return c.RunE(c, args)
	}
	if len(c.sub) > 0 && len(args) == 0 {
		return errors.New("missing command")
	}
	return nil
}

package shell

import (
	"strings"
)

type ParsedCommand struct {
	Name string
	Args []string
}

func ParseCommand(line string) ParsedCommand {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return ParsedCommand{}
	}

	return ParsedCommand{
		Name: parts[0],
		Args: parts[1:],
	}
}

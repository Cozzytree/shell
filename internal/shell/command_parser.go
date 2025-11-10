package shell

import (
	"strings"
)

type ParsedCommand struct {
	Name string
	Args []string
}

func ParseCommand(line string) ParsedCommand {
	var args []string
	var current strings.Builder
	var inSingleQuote, inDoubleQuote bool

	for i := 0; i < len(line); i++ {
		c := line[i]
		switch c {
		case '\'':
			if !inDoubleQuote {
				inSingleQuote = !inSingleQuote
				continue
			}
			current.WriteByte(c)
		case '"':
			if !inSingleQuote {
				inDoubleQuote = !inDoubleQuote
				continue
			}
			current.WriteByte(c)
		case ' ', '\t':
			if inSingleQuote || inDoubleQuote {
				current.WriteByte(c)
			} else if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(c)
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	if len(args) == 0 {
		return ParsedCommand{}
	}

	return ParsedCommand{
		Name: args[0],
		Args: args[1:],
	}
}

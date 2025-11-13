package shell

import (
	"strings"
)

type ParsedCommand struct {
	Name string
	Args []string
}

// func ParseCommand(line string) ParsedCommand {
// 	var args []string
// 	var current strings.Builder
// 	var inSingleQuote, inDoubleQuote bool

// 	for i := 0; i < len(line); i++ {
// 		c := line[i]
// 		switch {
// 		case c == '\\':
// 			if !inSingleQuote && !inDoubleQuote {
// 				i++
// 				if i < len(line) {
// 					if line[i] == '\'' && !inDoubleQuote {
// 						inSingleQuote = true
// 					}
// 					if line[i] == '"' && !inSingleQuote {
// 						inDoubleQuote = true
// 					}
// 					current.WriteByte(line[i])
// 				}
// 			}
// 		case c == '\'':
// 			if !inDoubleQuote {
// 				inSingleQuote = !inSingleQuote
// 				current.WriteByte(c)
// 			} else {
// 				current.WriteByte(c)
// 			}
// 		case c == '"':
// 			if !inSingleQuote {
// 				inDoubleQuote = !inDoubleQuote
// 				if i > 0 && line[i-1] != '\\' {
// 					current.WriteByte(c)
// 				}
// 			} else {
// 				current.WriteByte(c)
// 			}
// 		case c == ' ', c == '\t':
// 			if inSingleQuote || inDoubleQuote {
// 				current.WriteByte(c)
// 			} else if current.Len() > 0 {
// 				args = append(args, current.String())
// 				current.Reset()
// 			}
// 		default:
// 			current.WriteByte(c)
// 		}
// 	}

// 	if current.Len() > 0 {
// 		args = append(args, current.String())
// 	}

// 	if len(args) == 0 {
// 		return ParsedCommand{}
// 	}

// 	fmt.Println("args:", args)
// 	return ParsedCommand{
// 		Name: args[0],
// 		Args: args[1:],
// 	}
// }

func ParseCommand(line string) ParsedCommand {
	var args []string
	var current strings.Builder
	var inSingleQuote, inDoubleQuote bool
	// The core change: Quotes are generally removed.

	for i := 0; i < len(line); i++ {
		c := line[i]

		if inSingleQuote {
			// Inside single quotes, ONLY another single quote ends the quote.
			// Backslashes are treated as literal characters.
			if c == '\'' {
				inSingleQuote = false // End quote
				// Quote character is removed from the argument
			} else {
				current.WriteByte(c) // Literal character
			}
		} else if inDoubleQuote {
			// Inside double quotes, ONLY:
			// 1. Backslash followed by another backslash, double quote, or $
			// 2. A double quote ends the quote.
			switch c {
			case '"':
				inDoubleQuote = false // End quote
				// Quote character is removed from the argument
			case '\\':
				// Backslash escapes only certain characters inside double quotes
				i++
				if i < len(line) {
					nextChar := line[i]
					if nextChar == '\\' || nextChar == '"' || nextChar == '$' {
						current.WriteByte(nextChar) // Escaped character is literal
					} else {
						// Backslash did not escape one of the special chars,
						// so write both backslash and the next character (e.g., \a)
						current.WriteByte(c)
						current.WriteByte(nextChar)
					}
				} else {
					// Trailing backslash - literal backslash
					current.WriteByte(c)
				}
			default:
				current.WriteByte(c) // Literal character
			}
		} else { // Outside quotes (unquoted mode)
			switch c {
			case '\'':
				inSingleQuote = true // Start single quote
				// Quote character is removed from the argument
			case '"':
				inDoubleQuote = true // Start double quote
				// Quote character is removed from the argument
			case '\\':
				// Unquoted backslash escapes the next character (unless it's a newline)
				i++
				if i < len(line) {
					current.WriteByte(line[i]) // Write the escaped character literally
				} else {
					// Trailing backslash - literal backslash
					current.WriteByte(c)
				}
			case ' ', '\t':
				// Whitespace acts as a delimiter
				if current.Len() > 0 {
					args = append(args, current.String())
					current.Reset()
				}
			default:
				current.WriteByte(c) // Literal character
			}
		}
	}

	// Append the final argument if it exists
	if current.Len() > 0 {
		args = append(args, current.String())
	}

	// Error handling for unmatched quotes (optional but recommended)
	if inSingleQuote || inDoubleQuote {
		// In a real shell, this would typically be an error or continue the line.
		// fmt.Println("Warning: Unmatched quote.")
	}

	if len(args) == 0 {
		return ParsedCommand{}
	}

	return ParsedCommand{
		Name: args[0],
		Args: args[1:],
	}
}

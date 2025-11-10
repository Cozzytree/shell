package shell

import (
	"bufio"
	"io"
)

type Shell struct {
	reader *bufio.Reader
}

func NewShell(r io.Reader) *Shell {
	return &Shell{
		reader: bufio.NewReader(r),
	}
}

func (s *Shell) ReadCommand() (string, error) {
	line, err := s.reader.ReadBytes('\n')
	if err != nil {
		return "", err
	}
	return trimLine(line), nil
}

func trimLine(line []byte) string {
	n := len(line)
	if n > 0 && line[n-1] == '\n' {
		n--
	}
	if n > 0 && line[n-1] == '\r' {
		n--
	}

	return string(line[:n])
}

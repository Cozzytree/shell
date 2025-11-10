package shell

import (
	"bufio"
	"io"
)

type CommmandReader struct {
	Reader *bufio.Reader
}

func InitCommandReader(r io.Reader) *CommmandReader {
	return &CommmandReader{
		Reader: bufio.NewReader(r),
	}
}

func (c *CommmandReader) Read() (string, error) {
	lineByte, err := c.Reader.ReadBytes('\n')
	if err != nil {
		return "", err
	}

	return trimLine(lineByte), nil
}

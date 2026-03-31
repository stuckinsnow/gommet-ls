package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Conn struct {
	reader *bufio.Reader
	writer io.Writer
}

func NewConn(in io.Reader, out io.Writer) *Conn {
	return &Conn{
		reader: bufio.NewReader(in),
		writer: out,
	}
}

type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NullResult emits "result": null in JSON responses.
var NullResult = json.RawMessage("null")

func (c *Conn) ReadMessage() (*Message, error) {
	headers := make(map[string]string)
	
	for {
		line, err := c.reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	
	lengthStr, ok := headers["Content-Length"]
	if !ok {
		return nil, fmt.Errorf("missing Content-Length header")
	}
	
	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return nil, fmt.Errorf("invalid Content-Length: %w", err)
	}
	
	content := make([]byte, length)
	if _, err := io.ReadFull(c.reader, content); err != nil {
		return nil, err
	}
	
	var msg Message
	if err := json.Unmarshal(content, &msg); err != nil {
		return nil, err
	}
	
	msg.JSONRPC = "2.0"
	return &msg, nil
}

func (c *Conn) WriteMessage(msg *Message) error {
	msg.JSONRPC = "2.0"
	
	content, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(content))
	
	if _, err := c.writer.Write([]byte(header)); err != nil {
		return err
	}
	
	if _, err := c.writer.Write(content); err != nil {
		return err
	}
	
	return nil
}

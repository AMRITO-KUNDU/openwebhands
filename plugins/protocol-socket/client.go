package socket

import (
	"agentbrowser/contracts"
	"bufio"
	"encoding/json"
	"fmt"
	"net"
)

// Client is a connection to a running agentbrowser daemon. It holds one buffered
// reader so many commands can be sent and received over the same connection.
type Client struct {
	conn net.Conn
	sc   *bufio.Scanner
}

// Dial connects to the daemon at path.
func Dial(path string) (*Client, error) {
	if path == "" {
		path = DefaultPath()
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	return &Client{conn: conn, sc: sc}, nil
}

// Send writes one command and reads its reply. Set AGENTBROWSER_CLIENT to give
// this client its own workspace on a shared daemon; leave it unset to use the
// daemon's single workspace, which is what a person at a terminal wants.
func (c *Client) Send(req Request) (Response, error) {
	if req.Client == "" {
		req.Client = contracts.Env("CLIENT")
	}
	b, err := json.Marshal(req)
	if err != nil {
		return Response{}, err
	}
	if _, err := c.conn.Write(append(b, '\n')); err != nil {
		return Response{}, err
	}
	if !c.sc.Scan() {
		return Response{}, fmt.Errorf("no response from daemon")
	}
	var resp Response
	if err := json.Unmarshal(c.sc.Bytes(), &resp); err != nil {
		return Response{}, fmt.Errorf("bad response: %w", err)
	}
	return resp, nil
}

// Close closes the connection.
func (c *Client) Close() error { return c.conn.Close() }

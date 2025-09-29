package hl7mllp

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

// Client is a minimal MLLP sender implementation placeholder.
type Client struct {
	Address string
	Dialer  func(network, address string) (net.Conn, error)
	Timeout time.Duration
}

// New constructs a new MLLP client placeholder.
func New(address string) *Client {
	return &Client{Address: address, Dialer: net.Dial, Timeout: 5 * time.Second}
}

// Send transmits the HL7 payload to the configured endpoint.
func (c *Client) Send(ctx context.Context, msg domain.HL7Message) error {
	if c.Address == "" {
		return fmt.Errorf("hl7mllp: address required")
	}
	dial := c.Dialer
	if dial == nil {
		dial = net.Dial
	}
	conn, err := dial("tcp", c.Address)
	if err != nil {
		return err
	}
	defer conn.Close()
	var deadline time.Time
	if d, ok := ctx.Deadline(); ok {
		deadline = d
	} else {
		deadline = time.Now().Add(c.Timeout)
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	payload := encode(msg)
	_, err = conn.Write(payload)
	return err
}

func encode(msg domain.HL7Message) []byte {
	var segments []string
	for _, seg := range msg.Segments {
		segments = append(segments, fmt.Sprintf("%s|%s", seg.Name, join(seg.Fields)))
	}
	body := strings.Join(segments, "\r")
	payload := make([]byte, 0, len(body)+3)
	payload = append(payload, 0x0b)
	payload = append(payload, []byte(body)...)
	payload = append(payload, 0x1c, 0x0d)
	return payload
}

func join(parts []string) string {
	return strings.Join(parts, "|")
}

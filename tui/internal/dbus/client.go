package dbus

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	WellKnownName = "com.tuxedocomputers.tccd"
	ObjectPath    = "/com/tuxedocomputers/tccd"
)

// ErrNotConnected is returned when the D-Bus client has no live connection.
var ErrNotConnected = errors.New("dbus: not connected")

// methodPrefixes the daemon interface onto a bare method name; godbus requires the
// interface to be part of the method string (e.g. "com.tuxedocomputers.tccd.GetDeviceName").
func (c *Client) method(name string) string { return WellKnownName + "." + name }

// Signal is an alias for the godbus Signal type so callers don't need the
// vendor import.
type Signal = dbus.Signal

// Client wraps a connection to the daemon's D-Bus object.
type Client struct {
	conn *dbus.Conn
	path dbus.ObjectPath
}

// Connect dials the system bus. Errors here are non-fatal: the TUI shows a
// retry banner and re-checks each tick.
func Connect() (*Client, error) {
	// SystemBus is ready to use (Auth/Hello performed); SystemBusPrivate is
	// not, and calls on it would hang waiting for replies that never arrive.
	conn, err := dbus.SystemBus()
	if err != nil {
		return nil, fmt.Errorf("dbus: %w", err)
	}
	return &Client{conn: conn, path: dbus.ObjectPath(ObjectPath)}, nil
}

func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) Call(method string) ([]interface{}, error) {
	if c == nil || c.conn == nil {
		return nil, ErrNotConnected
	}
	call := c.conn.Object(WellKnownName, c.path).Call(c.method(method), 0)
	if call.Err != nil {
		return nil, call.Err
	}
	return call.Body, nil
}

func (c *Client) getString(method string) (string, error) {
	out, err := c.Call(method)
	if err != nil {
		return "", err
	}
	if len(out) != 1 {
		return "", fmt.Errorf("dbus: %s returned %d args", method, len(out))
	}
	s, ok := out[0].(string)
	if !ok {
		return "", fmt.Errorf("dbus: %s returned non-string %T", method, out[0])
	}
	return s, nil
}

func (c *Client) getBool(method string) (bool, error) {
	out, err := c.Call(method)
	if err != nil {
		return false, err
	}
	if len(out) != 1 {
		return false, fmt.Errorf("dbus: %s returned %d args", method, len(out))
	}
	b, ok := out[0].(bool)
	if !ok {
		return false, fmt.Errorf("dbus: %s returned non-bool %T", method, out[0])
	}
	return b, nil
}

func (c *Client) getInt(method string) (int32, error) {
	out, err := c.Call(method)
	if err != nil {
		return 0, err
	}
	if len(out) != 1 {
		return 0, fmt.Errorf("dbus: %s returned %d args", method, len(out))
	}
	switch v := out[0].(type) {
	case int32:
		return v, nil
	case int:
		return int32(v), nil
	case uint32:
		return int32(v), nil
	case int64:
		return int32(v), nil
	case uint:
		return int32(v), nil
	}
	return 0, fmt.Errorf("dbus: %s returned non-int %T", method, out[0])
}

func (c *Client) getStringSlice(method string) ([]string, error) {
	out, err := c.Call(method)
	if err != nil {
		return nil, err
	}
	if len(out) != 1 {
		return nil, fmt.Errorf("dbus: %s returned %d args", method, len(out))
	}
	switch slice := out[0].(type) {
	case []string:
		return slice, nil
	case []interface{}:
		s := make([]string, 0, len(slice))
		for _, v := range slice {
			if str, ok := v.(string); ok {
				s = append(s, str)
			}
		}
		return s, nil
	}
	return nil, fmt.Errorf("dbus: %s returned %T", method, out[0])
}

// GetJSON fetches a JSON-string method and unmarshals it.
func (c *Client) GetJSON(method string, dest any) error {
	raw, err := c.getString(method)
	if err != nil {
		return err
	}
	if strings.TrimSpace(raw) == "" || raw == "{}" {
		return nil
	}
	return json.Unmarshal([]byte(raw), dest)
}

func (c *Client) GetString(method string) (string, error) { return c.getString(method) }
func (c *Client) GetBool(method string) (bool, error)     { return c.getBool(method) }
func (c *Client) GetInt(method string) (int32, error)     { return c.getInt(method) }

func (c *Client) GetStringSlice(method string) ([]string, error) {
	return c.getStringSlice(method)
}

// CallOut invokes a write method with one in-arg.
func (c *Client) CallOut(method string, in any) (interface{}, error) {
	if c == nil || c.conn == nil {
		return nil, ErrNotConnected
	}
	call := c.conn.Object(WellKnownName, c.path).Call(c.method(method), 0, in)
	if call.Err != nil {
		return nil, call.Err
	}
	if len(call.Body) == 0 {
		return nil, nil
	}
	return call.Body[0], nil
}

// CallOutBool invokes a write method with one in-arg and returns the 'b' out-arg.
func (c *Client) CallOutBool(method string, in any) (bool, error) {
	out, err := c.CallOut(method, in)
	if err != nil {
		return false, err
	}
	if out == nil {
		return false, fmt.Errorf("dbus: %s returned no out-arg", method)
	}
	b, ok := out.(bool)
	if !ok {
		return false, fmt.Errorf("dbus: %s returned non-bool %T", method, out)
	}
	return b, nil
}

// CallOutNoOut invokes a write method with one in-arg that returns nothing.
func (c *Client) CallOutNoOut(method string, in any) error {
	if c == nil || c.conn == nil {
		return ErrNotConnected
	}
	call := c.conn.Object(WellKnownName, c.path).Call(c.method(method), 0, in)
	if call.Err != nil {
		return call.Err
	}
	return nil
}

// ConsumeModeReapplyPending reads and clears the daemon's "reapply pending" flag.
// Idempotent: returns true only when the flag was set and is now cleared.
func (c *Client) ConsumeModeReapplyPending() (bool, error) {
	out, err := c.Call("ConsumeModeReapplyPending")
	if err != nil {
		return false, err
	}
	if len(out) != 1 {
		return false, fmt.Errorf("dbus: ConsumeModeReapplyPending returned %d args", len(out))
	}
	b, ok := out[0].(bool)
	if !ok {
		return false, fmt.Errorf("dbus: ConsumeModeReapplyPending returned non-bool %T", out[0])
	}
	return b, nil
}

// SubscribeModeReapplyPending registers a match for the daemon's ModeReapplyPendingChanged
// signal and funnels received signals into ch. The caller must re-arm a tea.Cmd to
// re-subscribe after each signal.
func (c *Client) SubscribeModeReapplyPending(ch chan<- *dbus.Signal) error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("dbus: not connected")
	}
	if err := c.conn.AddMatchSignal(
		dbus.WithMatchInterface(WellKnownName),
		dbus.WithMatchMember("ModeReapplyPendingChanged"),
		dbus.WithMatchObjectPath(c.path),
	); err != nil {
		return err
	}
	c.conn.Signal(ch)
	return nil
}

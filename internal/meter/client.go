// Package meter implements a strictly read-only SCPI client.
package meter

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"io"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const MaxImage = 4_000_000

// Permit is an exact allowlist. Even queries such as READ?, MEAS? and SYST:ERR?
// are excluded because they trigger measurements, configure, or consume state.
func Permit(command string) bool {
	switch command {
	case "*IDN?", "CONF?", "SENS:FUNC?", "FETC?", "FETC2?", "CALC:FUNC?", "CALC:STAT?", "CALC:POW?", "CALC:AVER:AVER?", "CALC:AVER:MIN?", "CALC:AVER:MAX?", "CALC:AVER:COUN?", "CALC:LIM:LOW?", "CALC:LIM:UPP?", "SENS:ADCR?", "HCOP:DATA?", "UNIT:TEMP?":
		return true
	}
	for _, function := range []string{"VOLT", "VOLT:AC", "CURR", "CURR:AC", "RES", "FRES", "CAP"} {
		for _, suffix := range []string{"RANG?", "RANG:AUTO?", "NULL:STAT?", "NULL:VAL?"} {
			if command == "SENS:"+function+":"+suffix {
				return true
			}
		}
	}
	return false
}

type Client struct {
	conn   net.Conn
	reader *bufio.Reader
	mu     sync.Mutex
}

func Dial(ctx context.Context, address string) (*Client, error) {
	conn, err := (&net.Dialer{Timeout: 6 * time.Second}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetNoDelay(true)
	}
	return FromConn(conn), nil
}

// FromConn allows offline tests and native transport adapters; the same
// read-only command restriction applies to every transport.
func FromConn(conn net.Conn) *Client {
	return &Client{conn: conn, reader: bufio.NewReaderSize(conn, 65536)}
}
func (c *Client) Close() error { return c.conn.Close() }
func (c *Client) send(command string) error {
	if !Permit(command) {
		return fmt.Errorf(i18n.T("Command blocked: %q"), command)
	}
	_ = c.conn.SetDeadline(time.Now().Add(8 * time.Second))
	_, err := io.WriteString(c.conn, command+"\n")
	return err
}
func (c *Client) Text(command string) (string, error) {
	return c.TextTimeout(command, 8*time.Second)
}
func (c *Client) TextTimeout(command string, timeout time.Duration) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if command == "HCOP:DATA?" {
		return "", errors.New(i18n.T("Binary response cannot be read as text"))
	}
	if err := c.send(command); err != nil {
		return "", err
	}
	_ = c.conn.SetDeadline(time.Now().Add(timeout))
	for {
		line, err := c.reader.ReadString('\n')
		if len(line) > 65536 {
			return "", errors.New(i18n.T("Text response too large"))
		}
		if err != nil {
			return "", err
		}
		line = strings.TrimSpace(line)
		if line != "" {
			return line, nil
		}
	}
}
func (c *Client) Screenshot() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.send("HCOP:DATA?"); err != nil {
		return nil, err
	}
	// Image generation and transfer can take much longer than a numeric query.
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	data, err := ReadBlock(c.reader)
	if err != nil {
		// An incomplete binary reply must never become a measurement response.
		_ = c.conn.Close()
	}
	return data, err
}

// ReadBlock handles fragmented definite-length IEEE 488.2 blocks and keeps a
// trailing LF for the next Text call. Embedded newlines are ordinary image data.
func ReadBlock(r *bufio.Reader) ([]byte, error) {
	marker, err := r.ReadByte()
	for err == nil && (marker == '\n' || marker == '\r') {
		marker, err = r.ReadByte()
	}
	if err != nil {
		return nil, err
	}
	if marker != '#' {
		return nil, errors.New(i18n.T("Screenshot has no binary header"))
	}
	digit, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	if digit < '1' || digit > '9' {
		return nil, errors.New(i18n.T("Unknown binary block length"))
	}
	length := make([]byte, int(digit-'0'))
	if _, err = io.ReadFull(r, length); err != nil {
		return nil, err
	}
	for _, b := range length {
		if b < '0' || b > '9' {
			return nil, errors.New(i18n.T("Invalid binary header"))
		}
	}
	count, err := strconv.Atoi(string(length))
	if err != nil || count <= 0 || count > MaxImage {
		return nil, errors.New(i18n.T("Invalid image size"))
	}
	data := make([]byte, count)
	_, err = io.ReadFull(r, data)
	return data, err
}

func Number(s string) (float64, error) {
	value, err := strconv.ParseFloat(strings.Trim(s, "\" \r\n"), 64)
	if err == nil && (math.IsNaN(value) || math.IsInf(value, 0)) {
		err = errors.New(i18n.T("Non-finite reading"))
	}
	return value, err
}
func Unquote(s string) string { return strings.Trim(s, "\" \r\n") }

type State struct {
	FrequencySecondary bool    `json:"frequency_secondary"`
	Function           string  `json:"function"`
	Configuration      string  `json:"configuration"`
	Calculation        string  `json:"calculation"`
	CalculationOn      bool    `json:"calculation_on"`
	ADC                string  `json:"adc"`
	Range              float64 `json:"range"`
	Auto               bool    `json:"auto"`
	SecondRange        float64 `json:"second_range"`
	SecondAuto         bool    `json:"second_auto"`
	NullState          string  `json:"null_state"`
	NullValue          string  `json:"null_value"`
	SecondNullState    string  `json:"second_null_state"`
	SecondNullValue    string  `json:"second_null_value"`
	Lower              float64 `json:"lower"`
	Upper              float64 `json:"upper"`
	TemperatureUnit    string  `json:"temperature_unit"`
}

// FetchStatus is the fast dashboard's small metadata set. It never requests an
// image or changes measurement configuration. Numeric FETC polling is separate.
func FetchStatus(c *Client) (s State, err error) {
	get := func(q string) string {
		if err != nil {
			return ""
		}
		var text string
		text, err = c.TextTimeout(q, 2*time.Second)
		return Unquote(text)
	}
	s.Function = get("SENS:FUNC?")
	s.Configuration = get("CONF?")
	// Firmware 01.400 reports FREQ for AC voltage plus frequency, but
	// FETC? remains the voltage and FETC2? supplies the frequency.
	if s.Function == "FREQ" && strings.HasPrefix(s.Configuration, "FREQ:VOLT,") {
		s.Function = "VOLT:AC"
		s.FrequencySecondary = true
	}
	s.Calculation = get("CALC:FUNC?")
	s.CalculationOn = get("CALC:STAT?") == "1"
	if s.Function == "SENS" {
		s.TemperatureUnit = get("UNIT:TEMP?")
	}
	return s, err
}

func (s State) Power() bool {
	return s.Calculation == "POW" && s.CalculationOn && (s.Function == "VOLT" || s.Function == "CURR")
}
func (s State) Unit() string {
	switch s.Function {
	case "VOLT", "VOLT:AC":
		return "V"
	case "CURR", "CURR:AC":
		return "A"
	case "RES", "FRES":
		return "Ω"
	case "CAP":
		return "F"
	}
	return ""
}
func (s State) SecondUnit() string {
	if s.Function == "VOLT" {
		return "A"
	}
	return "V"
}
func FetchState(c *Client) (s State, err error) {
	get := func(q string) string {
		if err != nil {
			return ""
		}
		var text string
		text, err = c.Text(q)
		return Unquote(text)
	}
	s.Function = get("SENS:FUNC?")
	s.Configuration = get("CONF?")
	s.Calculation = get("CALC:FUNC?")
	s.CalculationOn = get("CALC:STAT?") == "1"
	s.ADC = get("SENS:ADCR?")
	if s.Unit() != "" {
		prefix := "SENS:" + s.Function + ":"
		var e error
		s.Range, e = Number(get(prefix + "RANG?"))
		if err == nil && e != nil {
			err = e
		}
		s.Auto = get(prefix+"RANG:AUTO?") == "1"
		s.NullState = get(prefix + "NULL:STAT?")
		s.NullValue = get(prefix + "NULL:VAL?")
	}
	if s.Power() {
		function := "VOLT"
		if s.Function == "VOLT" {
			function = "CURR"
		}
		prefix := "SENS:" + function + ":"
		var e error
		s.SecondRange, e = Number(get(prefix + "RANG?"))
		if err == nil && e != nil {
			err = e
		}
		s.SecondAuto = get(prefix+"RANG:AUTO?") == "1"
		s.SecondNullState = get(prefix + "NULL:STAT?")
		s.SecondNullValue = get(prefix + "NULL:VAL?")
	}
	if s.Calculation == "LIM" && s.CalculationOn {
		var e error
		s.Lower, e = Number(get("CALC:LIM:LOW?"))
		if err == nil && e != nil {
			err = e
		}
		s.Upper, e = Number(get("CALC:LIM:UPP?"))
		if err == nil && e != nil {
			err = e
		}
	}
	return s, err
}

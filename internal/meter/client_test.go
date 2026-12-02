package meter

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
)

func TestReadOnly(t *testing.T) {
	for _, q := range []string{"*RST", "*SAV 4", "SYST:SET #14test", "READ?", "INIT", "MEAS:VOLT?", "CONF:VOLT", "SYST:ERR?", "FETC?\n*RST", "CALC ON"} {
		if Permit(q) {
			t.Fatal("unsafe command permitted:", q)
		}
	}
	for _, q := range []string{"*IDN?", "HCOP:DATA?", "FETC2?", "SENS:VOLT:AC:RANG:AUTO?", "SENS:CURR:NULL:VAL?"} {
		if !Permit(q) {
			t.Fatal(q)
		}
	}
}
func TestBlockAndTrailingLF(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	done := make(chan error, 1)
	go func() {
		defer b.Close()
		content := []byte("\n#211BMtest\ntext\n42\n")
		for _, v := range content {
			if _, err := b.Write([]byte{v}); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	r := bufio.NewReader(a)
	data, err := ReadBlock(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, []byte("BMtest\ntext")) {
		t.Fatalf("%q", data)
	}
	tail, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(tail) != "\n42\n" {
		t.Fatalf("tail=%q", tail)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestRejectBadBlocks(t *testing.T) {
	for _, input := range []string{"#0", "#9abcdefghi", "#74000001", "x", "#14ab"} {
		if _, err := ReadBlock(bufio.NewReader(strings.NewReader(input))); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
}

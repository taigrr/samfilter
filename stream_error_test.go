package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

// Readers may return the final bytes and an error in the same call.
type terminalErrorReader struct {
	data *strings.Reader
	err  error
}

func (reader terminalErrorReader) Read(buffer []byte) (int, error) {
	count, err := reader.data.Read(buffer)
	if reader.data.Len() == 0 {
		return count, reader.err
	}
	return count, err
}

func TestFilterSAM_DataAndTerminalError(t *testing.T) {
	record := "read1\t0\tchr1\t100\t60\t4M\t*\t0\t0\tACGT\t*"
	header := "@HD\tVN:1.6"
	readErr := errors.New("input disconnected")
	for _, test := range []struct {
		name     string
		terminal error
	}{
		{name: "EOF", terminal: io.EOF},
		{name: "read failure", terminal: readErr},
	} {
		for _, newline := range []bool{false, true} {
			name := test.name + "/unterminated"
			input := header + "\n" + record
			if newline {
				name = test.name + "/terminated"
				input += "\n"
			}
			t.Run(name, func(t *testing.T) {
				var output bytes.Buffer
				reader := terminalErrorReader{data: strings.NewReader(input), err: test.terminal}
				err := filterSAM(reader, &output, []string{"read1"})
				if test.terminal == io.EOF {
					if err != nil {
						t.Fatalf("unexpected EOF error: %v", err)
					}
				} else {
					if !errors.Is(err, readErr) {
						t.Fatalf("expected wrapped read error, got %v", err)
					}
					if !strings.Contains(err.Error(), "reading SAM input") {
						t.Fatalf("missing read context: %v", err)
					}
				}
				if want := header + "\n" + record + "\n"; output.String() != want {
					t.Fatalf("output = %q, want %q", output.String(), want)
				}
			})
		}
	}
}

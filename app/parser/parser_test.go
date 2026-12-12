package parser_test

import (
	"bufio"
	"strings"
	"testing"

	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/stretchr/testify/assert"
)

func TestParseSimpleString(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r       *bufio.Reader
		want    parser.Value
		wantErr bool
	}{
		{
			"simple string",
			bufio.NewReader(strings.NewReader("+OK\r\n")),
			parser.Value{
				Kind: parser.StrKind,
				Str:  []byte("OK"),
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parser.ParseSimpleString(tt.r)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ParseSimpleString() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ParseSimpleString() succeeded unexpectedly")
			}
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("ParseSimpleString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseBulkString(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r       *bufio.Reader
		want    parser.Value
		wantErr bool
	}{
		{
			"ok case",
			bufio.NewReader(strings.NewReader("$5\r\nhello\r\n")),
			parser.Value{Kind: parser.StrKind, Str: []byte("hello")},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parser.ParseBulkString(tt.r)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ParseBulkString() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ParseBulkString() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("ParseBulkString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r       *bufio.Reader
		want    parser.Value
		wantErr bool
	}{
		{
			"simple string",
			bufio.NewReader(strings.NewReader("+PONG\r\n")),
			parser.Value{Kind: parser.StrKind, Str: []byte("PONG")},
			false,
		},
		{
			"bulk string",
			bufio.NewReader(strings.NewReader("$5\r\nhello\r\n")),
			parser.Value{Kind: parser.StrKind, Str: []byte("hello")},
			false,
		},
		{
			"array",
			bufio.NewReader(strings.NewReader("*2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n")),
			parser.Value{Kind: parser.ArrayKind, Array: []parser.Value{
				{Kind: parser.StrKind, Str: []byte("ECHO")},
				{Kind: parser.StrKind, Str: []byte("hi")},
			},
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parser.ParseValue(tt.r)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ParseValue() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ParseValue() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("ParseValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

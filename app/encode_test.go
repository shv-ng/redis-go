package main_test

import (
	"testing"

	main "github.com/codecrafters-io/redis-starter-go/app"
	"github.com/stretchr/testify/assert"
)

func TestEncodeToSimpleString(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		b    []byte
		want []byte
	}{
		{
			"ok",
			[]byte("OK"),
			[]byte("+OK\r\n"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.EncodeToSimpleString(tt.b)
			// TODO: update the condition below to compare got with tt.want.
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("EncodeToSimpleString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncodeToBulkString(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b    []byte
		want []byte
	}{
		// TODO: Add test cases.
		{
			"ok",
			[]byte("OK"),
			[]byte("$2\r\nOK\r\n"),
		},
		{
			"empty",
			[]byte(""),
			[]byte("$0\r\n\r\n"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.EncodeToBulkString(tt.b)
			// TODO: update the condition below to compare got with tt.want.
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("EncodeToBulkString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncodeToArray(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		b    [][]byte
		want []byte
	}{
		{
			"echo",
			[][]byte{[]byte("ECHO"), []byte("hi")},
			[]byte("*2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.EncodeToArray(tt.b)
			// TODO: update the condition below to compare got with tt.want.
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("EncodeToArray() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncodeToError(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want []byte
	}{
		{
			"simple error",
			"errr",
			[]byte("-ERR errr\r\n"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := main.EncodeToError(tt.s, main.ErrError)
			// TODO: update the condition below to compare got with tt.want.
			if !assert.Equal(t, tt.want, got) {
				t.Errorf("EncodeToError() = %v, want %v", got, tt.want)
			}
		})
	}
}

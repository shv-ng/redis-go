package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/core"
)

type Kind int

const (
	StrKind Kind = iota
	NullKind
	IntKind
	ArrayKind
)

type Value struct {
	Kind  Kind
	Str   []byte
	Int   int64
	Array []Value
}

var (
	crlf = []byte("\r\n")
)

func ExpectByte(r *bufio.Reader, a byte) error {
	b, err := r.ReadByte()
	if err != nil {
		return core.ErrProtocol
	}
	if b != a {
		return core.ErrProtocol
	}
	return nil
}

func ParseValue(r *bufio.Reader) (Value, error) {
	// uncomment to see raw bytes
	// buf := make([]byte, 8*1024)
	// n, err := r.Read(buf)
	//
	// fmt.Printf("buf: %q\n", buf[:n])
	//
	// return Value{}, err

	b, err := r.Peek(1)
	if err != nil && !errors.Is(err, io.EOF) {
		return Value{}, core.ErrProtocol
	}
	if len(b) != 1 {
		return Value{}, core.ErrProtocol
	}

	switch b[0] {
	case '+':
		return ParseSimpleString(r)
	case '$':
		return ParseBulkString(r)
	case '*':
		return ParseArray(r)
	default:
		return Value{}, core.ErrProtocol
	}
}

// e.g. +OK\r\n
func ParseSimpleString(r *bufio.Reader) (Value, error) {
	if err := ExpectByte(r, '+'); err != nil {
		return Value{}, err
	}

	b, err := r.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return Value{}, core.ErrProtocol
	}

	b, ok := bytes.CutSuffix(b, crlf)
	if !ok {
		return Value{}, core.ErrProtocol
	}

	return Value{
		Kind: StrKind,
		Str:  b,
	}, nil
}

// e.g. $5\r\nhello\r\n
func ParseBulkString(r *bufio.Reader) (Value, error) {
	if err := ExpectByte(r, '$'); err != nil {
		return Value{}, err
	}

	b, err := r.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return Value{}, core.ErrProtocol
	}

	b, ok := bytes.CutSuffix(b, crlf)
	if !ok {
		return Value{}, core.ErrProtocol
	}

	length, err := strconv.Atoi(string(b))
	if err != nil {
		return Value{}, core.ErrProtocol
	}

	if length == -1 {
		return Value{Kind: NullKind}, nil
	}

	length += 2 // for crlf
	data := make([]byte, length)
	for length > 0 {
		n, err := io.ReadFull(r, data)
		if err != nil {
			return Value{}, core.ErrProtocol
		}
		length -= n
	}

	data, ok = bytes.CutSuffix(data, crlf)
	if !ok {
		return Value{}, core.ErrProtocol
	}

	return Value{
		Kind: StrKind,
		Str:  data,
	}, nil
}

// e.g. *2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n
func ParseArray(r *bufio.Reader) (Value, error) {
	if err := ExpectByte(r, '*'); err != nil {
		return Value{}, err
	}

	b, err := r.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return Value{}, core.ErrProtocol
	}

	b, ok := bytes.CutSuffix(b, crlf)
	if !ok {
		return Value{}, core.ErrProtocol
	}

	count, err := strconv.Atoi(string(b))
	if err != nil {
		return Value{}, core.ErrProtocol
	}

	v := Value{
		Kind:  ArrayKind,
		Array: []Value{},
	}

	for range count {
		val, err := ParseValue(r)
		if err != nil {
			return Value{}, core.ErrProtocol
		}
		v.Array = append(v.Array, val)
	}
	return v, nil
}

func JoinValue(vals []Value, sep []byte) []byte {
	var buf [][]byte
	for _, v := range vals {
		switch v.Kind {
		case StrKind:
			buf = append(buf, v.Str)
		case IntKind:
			buf = append(buf, []byte(strconv.Itoa(int(v.Int))))
		case ArrayKind:
			buf = append(buf, JoinValue(v.Array, sep))
		default:
			continue
		}
	}

	return bytes.Join(buf, sep)
}

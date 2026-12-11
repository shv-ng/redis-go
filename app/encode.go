package main

import (
	"strconv"
)

type ErrorType int

const (
	ErrError ErrorType = iota
	WrongType
)

// OK -> +OK\r\n
func EncodeToSimpleString(b []byte) []byte {
	l := len(b)
	l += 1 // for +...
	l += 2 // for crlf

	buf := make([]byte, 0, l)
	buf = append(buf, '+')

	buf = append(buf, b...)
	buf = append(buf, '\r', '\n')

	return buf
}

// OK -> $2\r\nOK\r\n
func EncodeToBulkString(b []byte) []byte {
	l := len(b)

	buf := make([]byte, 0, l+16) // inc cap so any fit
	buf = append(buf, '$')

	buf = append(buf, []byte(strconv.Itoa(l))...)
	buf = append(buf, '\r', '\n')

	buf = append(buf, b...)
	buf = append(buf, '\r', '\n')

	return buf
}

// ECHO, hi -> *2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n
func EncodeToArray(b [][]byte) []byte {
	count := len(b)

	var buf []byte
	buf = append(buf, '*')

	buf = append(buf, []byte(strconv.Itoa(count))...)
	buf = append(buf, '\r', '\n')

	for i := range count {
		buf = append(buf, EncodeToBulkString(b[i])...)
	}

	return buf
}

func EncodeToError(s string, errType ErrorType) []byte {
	e := "-"
	switch errType {
	case WrongType:
		e += "WRONGTYPE "
	default:
		e += "ERR "
	}

	e += s + "\r\n"
	return []byte(e)
}

func EncodeNullBulkString() []byte {
	return []byte("$-1\r\n")
}

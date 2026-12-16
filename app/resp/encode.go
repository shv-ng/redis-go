package resp

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/errs"
)

// OK -> +OK\r\n
func ToSimpleString(b []byte) []byte {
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
func ToBulkString(b []byte) []byte {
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
func ToArray(b [][]byte) []byte {
	count := len(b)

	var buf []byte
	buf = append(buf, '*')

	buf = append(buf, []byte(strconv.Itoa(count))...)
	buf = append(buf, '\r', '\n')

	for i := range count {
		buf = append(buf, ToBulkString(b[i])...)
	}

	return buf
}

// array of array -> encoded arrar
func ToArrayRaw(b [][]byte) []byte {
	count := len(b)

	var buf []byte
	buf = append(buf, '*')

	buf = append(buf, []byte(strconv.Itoa(count))...)
	buf = append(buf, '\r', '\n')

	for i := range count {
		buf = append(buf, b[i]...)
	}

	return buf
}

// -1 -> :-1\r\n
func ToInt(n int) []byte {
	s := strconv.Itoa(n)
	return []byte(":" + s + "\r\n")
}

func ToError(err error, name ...any) []byte {

	msg := err.Error()
	if strings.Contains(msg, "%") {
		msg = fmt.Sprintf(msg, name...)
	}

	if errors.Is(err, errs.ErrWrongType) {
		return fmt.Appendf(nil, "-WRONGTYPE %s\r\n", msg)
	}
	if errors.Is(err, errs.ErrExecAbort) {
		return fmt.Appendf(nil, "-EXECABORT %s\r\n", msg)
	}
	return fmt.Appendf(nil, "-ERR %s\r\n", msg)
}

func NullBulkString() []byte {
	return []byte("$-1\r\n")
}

func NullArray() []byte {
	return []byte("*-1\r\n")
}

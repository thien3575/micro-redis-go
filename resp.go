package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

var errProtocol = errors.New("ERR Protocol error")

const (
	maxArgs    = 64      // số phần tử tối đa trong *N
	maxBulkLen = 1 << 20 // 1 MB cho mỗi chuỗi $L
)

func ReadCommand(Rbuf *bufio.Reader) ([]string, error) {
	var FirstByte [1]byte
	if _, err := io.ReadFull(Rbuf, FirstByte[:]); err != nil {
		// if err == io.EOF , perferct end
		return nil, err
	}
	if FirstByte[0] != '*' {
		return nil, fmt.Errorf("%w: expected '*'", errProtocol)
	}
	line, err := Rbuf.ReadString(byte('\n'))
	if err != nil {
		return nil, midCommand(err)
	}
	if len(line) < 3 || line[len(line)-2] != '\r' {
		return nil, fmt.Errorf("%w: no length or unexpected \\n", errProtocol)
	}
	text := line[:len(line)-2]
	arrayLen, err := strToIntRESP(text)
	if arrayLen > maxArgs {
		return nil, fmt.Errorf("%w: exceeded 64 commands", errProtocol)
	}
	if err != nil {
		return nil, err // log was implemented in the function
	}
	x := make([]string, arrayLen)
	for i := 0; i < arrayLen; i++ {
		if _, err = io.ReadFull(Rbuf, FirstByte[:]); err != nil {
			return nil, midCommand(err)
		}
		if FirstByte[0] != '$' {
			return nil, fmt.Errorf("%w: expected '$'", errProtocol)
		}
		line, err = Rbuf.ReadString(byte('\n'))
		if err != nil {
			return nil, midCommand(err)
		}
		if len(line) < 3 || line[len(line)-2] != '\r' {
			return nil, fmt.Errorf("%w: no length or unexpected \\n", errProtocol)
		}
		text := line[:len(line)-2]
		dataLen, err := strToIntRESP(text) //moi fix den day
		if dataLen > maxBulkLen {
			return nil, fmt.Errorf("%w: exceeded 1MB", errProtocol)
		}
		if err != nil {
			return nil, err
		}
		bulk := make([]byte, dataLen+2)
		if _, err = io.ReadFull(Rbuf, bulk); err != nil {
			return nil, midCommand(err)
		}
		if bulk[dataLen] != '\r' || bulk[dataLen+1] != '\n' {
			return nil, fmt.Errorf("%w bulkstring was not ended right", errProtocol)
		}
		x[i] = string(bulk[:dataLen])
	}
	return x, nil
}
func midCommand(err error) error {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}
func IntRESP(x int64) []byte {
	resp := []byte{':'}
	resp = strconv.AppendInt(resp, x, 10)
	resp = append(resp, '\r', '\n')
	return resp
}

func StringRESP(IsError bool, s string) []byte {
	var resp []byte
	if IsError {
		resp = []byte{'-'}
	} else {
		resp = []byte{'+'}
	}
	resp = append(resp, s...)
	resp = append(resp, '\r', '\n')
	return resp
}

func BulkStringRESP(data []byte) ([]byte, error) {
	const maxlen int = 536870912
	if len(data) > maxlen {
		return nil, fmt.Errorf("bulk string length %d exceeds maximum %d", len(data), maxlen)
	}
	resp := []byte{'$'}
	resp = strconv.AppendInt(resp, int64(len(data)), 10)
	resp = append(resp, '\r', '\n')
	resp = append(resp, data...)
	resp = append(resp, '\r', '\n')
	return resp, nil
}

func NullBulkStringRESP() []byte {
	return []byte("$-1\r\n")
}

func ArrayRESP(elements ...[]byte) []byte {
	resp := []byte{'*'}
	resp = strconv.AppendInt(resp, int64(len(elements)), 10)
	resp = append(resp, '\r', '\n')
	for _, element := range elements {
		resp = append(resp, element...)
	}
	return resp
}

func NullArrayRESP() []byte {
	return []byte("*-1\r\n")
}

func strToIntRESP(s string) (int, error) {
	var res int = 0
	for _, j := range s {
		if !('0' <= j && j <= '9') {
			return 0, fmt.Errorf("%w: not digits", errProtocol)
		}
		res = res*10 + int(j-'0')
	}
	if s[0] == '0' && res != 0 {
		return 0, fmt.Errorf("%w: redundant zeros in the start", errProtocol)
	}
	return res, nil
}

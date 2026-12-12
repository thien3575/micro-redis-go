package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const maxChunk = 64 << 20

func encodeFrame(cmd byte, key string, value string) []byte {
	var frame []byte
	frame = append(frame, cmd)
	frame = binary.LittleEndian.AppendUint32(frame, uint32(len(key)))
	frame = append(frame, key...)
	if cmd == byte(1) {
		frame = binary.LittleEndian.AppendUint32(frame, uint32(len(value)))
		frame = append(frame, value...)
	}
	return frame
}

func (e *KVEngine) AppendLog(frame []byte) error {
	//Saving the current cur position so we can return to it when writting data is error
	safeCur, err := e.f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err := e.f.Write(frame); err != nil {
		e.f.Truncate(safeCur)
		return err
	}
	return e.f.Sync()
}

func readChunk(r io.Reader) ([]byte, error) {
	var lenbuff [4]byte
	_, err := io.ReadFull(r, lenbuff[:])
	if err != nil {
		return nil, err
	}
	bufflen := binary.LittleEndian.Uint32(lenbuff[:])
	if bufflen > maxChunk {
		return nil, fmt.Errorf("độ dài %d vượt mức cho phép", bufflen)
	}
	buff := make([]byte, bufflen)
	_, err = io.ReadFull(r, buff)
	return buff, err
}

func (e *KVEngine) Load() error {
	if _, err := e.f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	var buff [1]byte
	for {
		safeCur, err := e.f.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}
		_, err = io.ReadFull(e.f, buff[:])
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if buff[0] != 1 && buff[0] != 0 {
			return fmt.Errorf("byte lệnh lạ %#02x ở vị trí %d", buff[0], safeCur)
		}
		var key []byte
		if key, err = readChunk(e.f); err != nil {
			if isTorn(err) {
				return e.f.Truncate(safeCur)
			}
			return err
		}
		if buff[0] == 0 {
			delete(e.storage, string(key))
			continue
		}
		var value []byte
		if value, err = readChunk(e.f); err != nil {
			if isTorn(err) {
				return e.f.Truncate(safeCur)
			}
			return err
		}
		e.storage[string(key)] = string(value)
	}

}
func isTorn(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

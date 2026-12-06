package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

type KVEngine struct {
	storage map[string]string
	f       *os.File
}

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
	buff := make([]byte, bufflen)
	_, err = io.ReadFull(r, buff)
	return buff, err
}

func (e *KVEngine) Load() error {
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
			return e.f.Truncate(safeCur)
		}
		if buff[0] == 0 {
			delete(e.storage, string(key))
			continue
		}
		var value []byte
		if value, err = readChunk(e.f); err != nil {
			return e.f.Truncate(safeCur)
		}
		e.storage[string(key)] = string(value)
	}

}
func main() {
	f, err := os.OpenFile("log.txt", os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	kve1 := KVEngine{make(map[string]string), f}
	if err = kve1.Load(); err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(">")
		if !scanner.Scan() {
			return
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "GET":
			if len(fields) != 2 {
				fmt.Println("Invalid command!")
				continue
			}
			kve1.get(fields[1])
		case "SET":
			if len(fields) != 3 {
				fmt.Println("Invalid command!")
				continue
			}
			kve1.set(fields[1], fields[2])
		case "DEL":
			if len(fields) != 2 {
				fmt.Println("Invalid command!")
				continue
			}
			kve1.del(fields[1])
		case "EXIT":
			return
		default:
			fmt.Println("Invalid command!")
		}
	}
}
func (e *KVEngine) get(key string) {
	s, ok := e.storage[key]
	if ok {
		fmt.Printf(">%s", s)
		fmt.Println()
		return
	}
	fmt.Println("Invalid Key")
}

func (e *KVEngine) set(key string, value string) {
	if (e.AppendLog(encodeFrame(1, key, value))) != nil {
		fmt.Println(">Failed")
		return
	}
	e.storage[key] = value
	fmt.Println(">Ok")
}

func (e *KVEngine) del(key string) {
	_, ok := e.storage[key]
	if !ok {
		fmt.Println(">Failed")
		return
	}
	if e.AppendLog(encodeFrame(0, key, "")) != nil {
		fmt.Println(">Failed")
		return
	}
	delete(e.storage, key)
	fmt.Println(">Ok")
}

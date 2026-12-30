package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"strings"
)

type KVEngine struct {
	storage map[string]string
	f       *os.File
	mu      sync.Mutex
}

func main() {
	f, err := os.OpenFile("log.txt", os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	db := &KVEngine{storage: make(map[string]string), f: f}
	if err = db.Load(); err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go serve(db, conn)
	}
}

func serve(db *KVEngine, conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	for {
		cmd, err := ReadCommand(r)
		if err != nil {
			if errors.Is(err, errProtocol) {
				w.Write(StringRESP(true, fmt.Sprintf("ERR %s", err.Error())))
				w.Flush()
			} else if !errors.Is(err, io.EOF) {
				log.Printf("Lost connection: %s", err.Error())
			}
			return
		}
		if len(cmd) == 0 {
			continue
		}
		w.Write(db.exec(cmd))
		if r.Buffered() == 0 {
			w.Flush()
		}
	}
}

var badArgs = StringRESP(true, "ERR wrong number of arguments")

func (e *KVEngine) exec(cmd []string) []byte {
	op := strings.ToUpper(cmd[0])
	e.mu.Lock()
	defer e.mu.Unlock()
	switch op {
	case "PING":
		return StringRESP(false, "PONG")
	case "GET":
		if len(cmd) != 2 {
			return badArgs
		}
		v, ok := e.get(cmd[1])
		if !ok {
			return NullBulkStringRESP()
		}
		resp, err := BulkStringRESP([]byte(v))
		if err != nil {
			log.Fatalf("%v", err)
		}
		return resp
	case "SET":
		if len(cmd) != 3 {
			return badArgs
		}
		if err := e.set(cmd[1], cmd[2]); err != nil {
			log.Fatalf("Failed to write log:%v", err)
		}
		return StringRESP(false, "OK")
	case "DEL":
		if len(cmd) != 2 {
			return badArgs
		}
		deleted, err := e.del(cmd[1])
		if err != nil {
			log.Fatalf("Failed to write log:%v", err)
		}
		if deleted {
			return IntRESP(1)
		}
		return IntRESP(0)
	default:
		return StringRESP(true, "ERR unknown command")
	}
}

func (e *KVEngine) get(key string) (string, bool) {
	v, ok := e.storage[key]
	return v, ok
}

func (e *KVEngine) set(key string, value string) error {
	if err := (e.AppendLog(encodeFrame(1, key, value))); err != nil {
		return err
	}
	e.storage[key] = value
	return nil
}

func (e *KVEngine) del(key string) (bool, error) {
	_, ok := e.storage[key]
	if !ok {
		return false, nil
	}
	if err := e.AppendLog(encodeFrame(0, key, "")); err != nil {
		return false, err
	}
	delete(e.storage, key)
	return true, nil
}

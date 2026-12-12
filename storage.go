package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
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
	scanner := bufio.NewScanner(conn)
	for {
		if _, err := conn.Write([]byte(">")); err != nil {
			return
		}
		if !scanner.Scan() {
			return
		}
		reply, quit := db.exec(scanner.Text())
		if quit {
			return
		}
		if _, err := conn.Write([]byte(reply)); err != nil {
			return
		}
	}
}
func (e *KVEngine) get(key string) string {
	s, ok := e.storage[key]
	if ok {
		return fmt.Sprintf(">%s\n", s)
	}
	return ("Invalid Key\n")
}

func (e *KVEngine) set(key string, value string) string {
	if (e.AppendLog(encodeFrame(1, key, value))) != nil {
		return ">Failed\n"
	}
	e.storage[key] = value
	return ">Ok\n"
}

func (e *KVEngine) del(key string) string {
	_, ok := e.storage[key]
	if !ok {
		return ">Failed\n"
	}
	if e.AppendLog(encodeFrame(0, key, "")) != nil {
		return ">Failed\n"
	}
	delete(e.storage, key)
	return ">Ok\n"
}

func (e *KVEngine) exec(s string) (reply string, quit bool) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return "", false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	switch fields[0] {
	case "GET":
		if len(fields) != 2 {
			return "Invalid command!\n", false
		}
		return e.get(fields[1]), false
	case "SET":
		if len(fields) != 3 {
			return "Invalid command!\n", false
		}
		return e.set(fields[1], fields[2]), false
	case "DEL":
		if len(fields) != 2 {
			return "Invalid command!\n", false
		}
		return e.del(fields[1]), false
	case "EXIT":
		return "", true
	default:
		return "Invalid command!\n", false
	}
}

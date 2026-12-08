package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type KVEngine struct {
	storage map[string]string
	f       *os.File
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
			scanner.Err()
			break
		}
		reply, quit := kve1.exec(scanner.Text())
		fmt.Print(reply)
		if quit {
			break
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

package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

func TestWriteFileAndLoadFile(t *testing.T) {
	aofPath := filepath.Join(t.TempDir(), "log.txt")
	f, err := os.OpenFile(aofPath, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	db1 := &KVEngine{storage: make(map[string]string), f: f}
	db1.set("a", "1")
	db1.set("b", "2")
	db1.del("b")
	//creating a new db
	f.Close()
	f, err = os.OpenFile(aofPath, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	db2 := &KVEngine{storage: make(map[string]string), f: f}
	defer f.Close()
	db2.Load()
	if db2.storage["a"] != "1" {
		t.Errorf("Data was not saved or loaded")
	}
	if _, ok := db2.storage["b"]; ok {
		t.Errorf("Del operation was not performed")
	}
}
func TestMultiClients(t *testing.T) {
	aofPath := filepath.Join(t.TempDir(), "log.txt")
	f, err := os.OpenFile(aofPath, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	db1 := &KVEngine{storage: make(map[string]string), f: f}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 1; i <= 100; i++ {
			db1.exec([]string{"SET", strconv.Itoa(i), strconv.Itoa(i)})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 1; i <= 100; i++ {
			db1.exec([]string{"SET", strconv.Itoa(i), strconv.Itoa(i * 2)})
		}
	}()
	wg.Wait()
	var checkboard [101]string
	for i := 1; i <= 100; i++ {
		checkboard[i] = db1.storage[strconv.Itoa(i)]
	}
	db1.storage = make(map[string]string)
	db1.Load()
	for i := 1; i <= 100; i++ {
		if checkboard[i] != db1.storage[strconv.Itoa(i)] {
			t.Errorf("Value difference at %d, with in RAM : %s | in DISK: %s", i, checkboard[i], db1.storage[strconv.Itoa(i)])
		}
	}
}

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"os"
	"time"
)

func main() {
	if os.Args[1] == "server" {
		listener, err := net.Listen("tcp4", os.Args[2])
		if err != nil {
			panic(err)
		}
		defer listener.Close()
		for {
			conn, err := listener.Accept()
			if err != nil {
				panic(err)
			}
			go func() {
				defer conn.Close()
				if _, err := io.Copy(conn, conn); err != nil {
					panic(err)
				}
			}()
		}
	}
	conn, err := net.DialTimeout("tcp4", os.Args[2], 3*time.Second)
	if err != nil {
		panic(err)
	}
	packet := bytes.Repeat([]byte("VortexROS"), 128)
	reply := make([]byte, len(packet))
	received := 0
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
			panic(err)
		}
		if _, err := conn.Write(packet); err != nil {
			panic(err)
		}
		if _, err := io.ReadFull(conn, reply); err != nil {
			panic(err)
		}
		if !bytes.Equal(packet, reply) {
			panic("echo differs")
		}
		received += len(reply)
		time.Sleep(200 * time.Millisecond)
	}
	if err := conn.Close(); err != nil {
		panic(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]int{"received_bytes": received, "duration_seconds": 15}); err != nil {
		panic(err)
	}
}

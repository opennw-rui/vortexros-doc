// Standalone UDP evidence probe for the isolated QEMU test, not product code.
package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

type reply struct { Payload string; Peer string }

func main() {
	if len(os.Args) < 4 { panic("server udp4|udp6 ADDRESS, or client udp4|udp6 TARGET SOURCE-PORT PAYLOAD COUNT") }
	network, address := os.Args[2], os.Args[3]
	if os.Args[1] == "server" {
		conn, err := net.ListenPacket(network, address)
		if err != nil { panic(err) }
		defer conn.Close()
		data := make([]byte, 4096)
		for {
			n, peer, err := conn.ReadFrom(data)
			if err != nil { panic(err) }
			row := reply{string(data[:n]), peer.String()}
			body, err := json.Marshal(row)
			if err != nil { panic(err) }
			fmt.Println(string(body))
			if _, err := conn.WriteTo(body, peer); err != nil { panic(err) }
		}
	}
	port, err := strconv.Atoi(os.Args[4]); if err != nil { panic(err) }
	count, err := strconv.Atoi(os.Args[6]); if err != nil { panic(err) }
	target, err := net.ResolveUDPAddr(network, address); if err != nil { panic(err) }
	conn, err := net.DialUDP(network, &net.UDPAddr{Port: port}, target); if err != nil { panic(err) }
	defer conn.Close()
	rows := []reply{}
	sent := 0
	failure := ""
	for i := 0; i < count; i++ {
		if err := conn.SetDeadline(time.Now().Add(2*time.Second)); err != nil { panic(err) }
		if _, err := conn.Write([]byte(os.Args[5])); err != nil { panic(err) }
		sent++
		data := make([]byte, 4096)
		n, err := conn.Read(data)
		if err != nil { failure=err.Error();break }
		var row reply
		if err := json.Unmarshal(data[:n], &row); err != nil { panic(err) }
		if row.Payload != os.Args[5] { panic("reply payload differs") }
		rows = append(rows, row)
		if count > 1 && i < count-1 { time.Sleep(650*time.Millisecond) }
	}
	if err := json.NewEncoder(os.Stdout).Encode(struct { Sent int; Received int; Replies []reply; Error string }{sent,len(rows),rows,failure}); err != nil { panic(err) }
}

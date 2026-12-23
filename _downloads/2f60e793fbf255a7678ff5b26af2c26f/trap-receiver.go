package main

import (
	"encoding/asn1"
	"fmt"
	"net"
	"os"
	"time"
)

type binding struct {
	Name  asn1.ObjectIdentifier
	Value asn1.RawValue
}
type pdu struct {
	RequestID   int
	ErrorStatus int
	ErrorIndex  int
	Variables   []binding
}
type message struct {
	Version   int
	Community []byte
	Data      asn1.RawValue
}

func main() {
	addr, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(os.Args[1], "1162"))
	if err != nil {
		panic(err)
	}
	receiver, err := net.ListenUDP("udp4", addr)
	if err != nil {
		panic(err)
	}
	defer receiver.Close()
	fmt.Println("LISTENING", addr)
	if err := receiver.SetReadDeadline(time.Now().Add(300 * time.Second)); err != nil {
		panic(err)
	}
	for i := 0; i < 12; i++ {
		buf := make([]byte, 65535)
		n, peer, err := receiver.ReadFromUDP(buf)
		if err != nil {
			panic(err)
		}
		var msg message
		if _, err = asn1.Unmarshal(buf[:n], &msg); err != nil {
			panic(err)
		}
		encoded, err := asn1.Marshal(asn1.RawValue{Class: 0, Tag: 16, IsCompound: true, Bytes: msg.Data.Bytes})
		if err != nil {
			panic(err)
		}
		var packet pdu
		if _, err = asn1.Unmarshal(encoded, &packet); err != nil {
			panic(err)
		}
		fmt.Printf("FROM %s bytes=%d", peer.IP, n)
		for _, v := range packet.Variables {
			fmt.Printf(" OID=%s", v.Name)
			if v.Value.Tag == 6 {
				var oid asn1.ObjectIdentifier
				if _, err = asn1.Unmarshal(v.Value.FullBytes, &oid); err != nil {
					panic(err)
				}
				fmt.Printf(" value=%s", oid)
			}
		}
		fmt.Println()
	}
}

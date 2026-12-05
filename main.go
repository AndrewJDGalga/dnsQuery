package main

import (
	"fmt"
	"net"
)

// can I use bools as 1bits?
type DNSHeadFlags struct {
	Qr     bool
	Opcode byte
	Aa     bool
	Tc     bool
	Rd     bool
	Ra     bool
	Z      byte //always false
	Rcode  byte
}

// https://www.rfc-editor.org/info/rfc1035/#section-4.1.1
type DNSHead struct {
	Id      int16 //unclear if unsigned?
	Flags   DNSHeadFlags
	Qdcount uint16
	Ancount uint16
	Nscount uint16
	Arcount uint16
}

func main() {
	conn, err := net.Dial("udp", "1.1.1.1:53")
	if err != nil {
		fmt.Println(err) //Goofy, but to see what do
	}
	defer conn.Close()

}

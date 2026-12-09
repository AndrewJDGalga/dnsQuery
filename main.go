package main

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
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
	Id      uint16
	Flags   DNSHeadFlags
	Qdcount uint16
	Ancount uint16
	Nscount uint16
	Arcount uint16
}

type DNSQ struct {
	Qname  []byte
	Qtype  uint16 //2 octect = 2bytes = uint16
	Qclass uint16
}

func encodeName(name string) ([]byte, error) {
	if len(name) == 0 {
		return nil, fmt.Errorf("encodeName: Empty string.")
	}
	if name == "." {
		return []byte{0x00}, nil
	}
	//root on end should be valid
	trimmed := strings.TrimSuffix(name, ".")

	var out []byte

	labels := strings.Split(trimmed, ".")

	for _, label := range labels {
		if len(label) == 0 {
			return nil, fmt.Errorf("encodeName: Invalid name: %s", label)
		}
		if len(label) > 63 {
			return nil, fmt.Errorf("encodedName: Label %s is %d characters long, and the limit is 63 characters", label, len(label))
		}

		out = append(out, byte(len(label)))
		out = append(out, label...)
	}

	out = append(out, 0x00)

	if len(out) > 255 {
		return nil, fmt.Errorf("encodedName: Output will be %d characters long, and the limit is 255 characters", len(out))
	}

	return out, nil
}

func generateID() (uint16, error) {
	var buf [2]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(buf[:]), nil
}

// types? https://www.rfc-editor.org/info/rfc1035/#section-3.2.2
func NewQ(name string) (*DNSQ, error) {
	coded, err := encodeName(name)
	if err != nil {
		return nil, err
	}

	return &DNSQ{
		Qname:  coded,
		Qtype:  0x0001,
		Qclass: 0x0001,
	}, nil
}

func main() {
	conn, err := net.Dial("udp", "1.1.1.1:53")
	if err != nil {
		fmt.Println(err) //Goofy, but to see what do
	}
	defer conn.Close()

}

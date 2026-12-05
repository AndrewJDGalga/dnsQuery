package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("udp", "1.1.1.1:53")
	if err != nil {
		fmt.Println(err) //Goofy, but to see what do
	}
	defer conn.Close()

}

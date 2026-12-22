package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

const addr = "127.0.0.1:49021"
const msg = "hello world!"

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func send(c net.Conn, s string) {
	n, err := c.Write([]byte(s))
	check(err)
	if n != len(s) {
		log.Fatal(io.ErrShortWrite)
	}
	log.Printf("%s Write %d %q", c.LocalAddr(), n, s)
}

func tcp() {
	l, err := net.Listen("tcp4", addr)
	check(err)
	defer l.Close()
	c, err := net.DialTimeout("tcp4", addr, 3*time.Second)
	check(err)
	s, err := l.Accept()
	check(err)
	deadline := time.Now().Add(3 * time.Second)
	check(c.SetDeadline(deadline))
	check(s.SetDeadline(deadline))
	log.Println("TCP connected", c.LocalAddr(), s.LocalAddr())
	send(c, msg[:6])
	send(c, msg[6:])
	check(c.(*net.TCPConn).CloseWrite())
	var got string
	buf := make([]byte, 3)
	for {
		n, e := s.Read(buf)
		if n > 0 {
			log.Printf("TCP server Read %d %q", n, buf[:n])
			got += string(buf[:n])
		}
		if e == io.EOF {
			break
		}
		check(e)
	}
	if got != msg {
		log.Fatal("TCP request mismatch")
	}
	log.Println("TCP server EOF")
	send(s, got)
	check(s.Close())
	reply, err := io.ReadAll(io.LimitReader(c, int64(len(msg)+1)))
	check(err)
	if string(reply) != msg {
		log.Fatal("TCP reply mismatch")
	}
	log.Printf("TCP client reply %q EOF", reply)
	check(c.Close())
}

func udp() {
	a, err := net.ResolveUDPAddr("udp4", addr)
	check(err)
	s, err := net.ListenUDP("udp4", a)
	check(err)
	defer s.Close()
	c, err := net.DialUDP("udp4", nil, a)
	check(err)
	defer c.Close()
	deadline := time.Now().Add(3 * time.Second)
	check(c.SetDeadline(deadline))
	check(s.SetDeadline(deadline))
	log.Println("UDP", c.LocalAddr(), s.LocalAddr())
	send(c, msg)
	buf := make([]byte, 64)
	n, peer, err := s.ReadFromUDP(buf)
	check(err)
	if peer.String() != c.LocalAddr().String() || string(buf[:n]) != msg {
		log.Fatal("UDP request mismatch")
	}
	log.Printf("UDP server ReadFrom %d %q", n, buf[:n])
	_, err = s.WriteToUDP(buf[:n], peer)
	check(err)
	n, err = c.Read(buf)
	check(err)
	if string(buf[:n]) != msg {
		log.Fatal("UDP reply mismatch")
	}
	log.Printf("UDP client reply %q", buf[:n])
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	tcp()
	udp()
	fmt.Println("PASS")
}

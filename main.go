package main

import (
	"fmt"
	"net"
	"os"

	"github.com/marwan-alanani/httpServer/internal"
)

func main() {
	srv, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error:%v", err)
	}
	defer srv.Close()
	for {
		conn, err := srv.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error:%v", err)
		}
		go func() {
			defer conn.Close()
			_, err := internal.HandleHttpConn(conn)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error:%v", err)
				return
			}

			_, _ = conn.Write([]byte(
				"HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nOK",
			))
		}()
	}
}

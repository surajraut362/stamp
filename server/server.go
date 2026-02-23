package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"strconv"

	"github.com/suraj/redis/config"
)

func RunSyncTCPServer() {
	log.Println("starting a synchronous TCP server on", config.Host, config.Port)

	var con_clients int = 0

	// listening to the configured host:port
	lsnr, err := net.Listen("tcp", config.Host+":"+strconv.Itoa(config.Port))
	if err != nil {
		panic(err)
	}
	defer lsnr.Close()

	fmt.Println("server is listening on", config.Host, ":", config.Port)

	for {
		// blocking call: waiting for the new client to connect
		c, err := lsnr.Accept()
		if err != nil {
			panic(err)
		}

		con_clients++
		log.Println("new client connected, total clients:", con_clients)

		// handle client in the same goroutine (synchronous)
		// handleClient(c)
		for {
			cmd,err := readCommand(c)
			if err != nil {
				c.Close()
				con_clients--
				log.Println("client disconnected, total clients:",c.RemoteAddr(),"concurrent clients",con_clients)
				if err==io.EOF {
					break
				}
				log.Println("error:", err)
			}

			log.Println("command",cmd)
			if err=respond(cmd,c);err!=nil{
				log.Println("error:", err)
			}
		}
	}
}

func handleClient(c net.Conn) {
	defer c.Close()

	buf := make([]byte, 1024)
	for {
		n, err := c.Read(buf)
		if err != nil {
			log.Println("client error:", err)
			return
		}

		// echo back for now
		data := buf[:n]
		log.Println("received:", string(data))
		c.Write(data)
	}
}

func readCommand(c net.Conn) (string, error) {
	// TODO: Max read in one shot is 512 bytes
	// To allow input > 512 bytes, then repeated read until
	// we get EOF or designated delimiter
	var buf []byte = make([]byte, 512)
	n, err := c.Read(buf[:])
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

func respond(cmd string, c net.Conn) error {
	if _, err := c.Write([]byte(cmd)); err != nil {
		return err
	}
	return nil
}

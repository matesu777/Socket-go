package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"

	"github.com/ChatTerminalGo/pkg"
)

func main() {
	mode := flag.String("mode", "server", "server or client")
	name := flag.String("name", "myUsername", "username")
	port := flag.Int("port", 8080, "port")
	ip := flag.String("ip", "0.0.0.0", "ip address")
	flag.Parse()

	if *mode == "server" {
		runServer(*ip, *port)
	} else{
		runClient(*ip, *port, *name)
	}

}

func runServer(ipStr string, port int) {
	ip := net.ParseIP(ipStr)
	socket, err := pkg.NewNetSocket(ip, port)
	if err != nil {
		panic(err)
	}
	defer socket.Close()

	fmt.Println("Server listening on", ipStr, port)

	clients := make(map[*pkg.NetSocket]bool)

	for {
		conn, err := socket.Accept()
		if err != nil {
			continue
		}

		fmt.Println("New client connected")

		clients[conn] = true

		go handleClient(conn, clients)
	}
}

func handleClient(conn *pkg.NetSocket, clients map[*pkg.NetSocket]bool) {
	defer conn.Close()

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil || n == 0 {
			delete(clients, conn)
			fmt.Println("Client disconnected")
			return
		}

		msg := string(buffer[:n])
		fmt.Print(msg)

		for client := range clients {
			if client != conn {
				client.Write([]byte(msg))
			}
		}
	}
}

func runClient(ipStr string, port int, name string) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		panic(err)
	}

	ip := net.ParseIP(ipStr).To4()
	sa := &syscall.SockaddrInet4{Port: port}
	copy(sa.Addr[:], ip)

	err = syscall.Connect(fd, sa)
	if err != nil {
		panic(err)
	}

	socket := &pkg.NetSocket{Fd: fd}
	defer socket.Close()

	fmt.Println("Connected to server")

	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := socket.Read(buffer)
			if err != nil || n == 0 {
				fmt.Println("Disconnected")
				os.Exit(0)
			}
			fmt.Print(string(buffer[:n]))
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	for {
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(name + ": " + text)
		socket.Write([]byte(text + "\n"))
	}
}
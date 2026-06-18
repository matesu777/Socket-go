# ChatTerminalGo

A simple terminal-based chat application (client and server) built in Go. Network communication is implemented using low-level socket handling through syscall system calls.

## How to use 

Make sure you have Go installed. You will need two terminal windows open: one to run the server and another (or more) for the clients.

### 1. Starting the server

In the first terminal, start the server by defining the IP address and port:
` ` `bash
go run main.go -mode=server -ip=127.0.0.1 -port=8080
` ` `

### 2. Connecting a Client
In the second terminal, connect to the server and provide your username:
` ` `bash
go run main.go -mode=client -ip=127.0.0.1 -port=8080 -name=MyUser
` ` `

## Flags

The application accepts the following command-line parameters:

* `-mode`: Defines the application behavior. Accepts values: `server` or `client` (default: `server`).
* `-ip`: The IP address for the server to listen on or for the client to connect to (default: `0.0.0.0`).
* `-port`: Connection port (default: `8080`).
* `-name`: Your username displayed in chat messages (default: `myUsername`).

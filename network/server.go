package network

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

const protocol = "tcp"

type Client struct {
	address string
}

func NewClient(address string) *Client {
	return &Client{address}
}

type Request struct {
	Command string
	Data    []byte
}

type Handler func([]byte) error

type Server struct {
	address  string
	handlers map[string]Handler
	listener net.Listener
}

func NewServer(address string) *Server {
	handlers := make(map[string]Handler)
	server := Server{address, handlers, nil}
	return &server
}

func (server *Server) RegisterHandler(cmd string, handler Handler) {
	server.handlers[cmd] = handler
}

func (server *Server) Start() {
	ln, err := net.Listen(protocol, server.address)
	if err != nil {
		log.Panic(err)
	}
	server.listener = ln
}

func (server *Server) Listen() {
	for {
		conn, err := server.listener.Accept()
		if err != nil {
			log.Panic(err)
		}
		go server.handleConnection(conn)
	}
}

func (server *Server) Stop() {
	server.listener.Close()
}

func (server *Server) SendCommand(client *Client, request *Request) {
	cmdBytes := commandToBytes(request.Command)
	requestBytes := append(cmdBytes[:], request.Data...)
	sendData(client, requestBytes)
}

func sendData(client *Client, data []byte) error {
	connection, err := net.Dial(protocol, client.address)
	if err != nil {
		return fmt.Errorf("Address '%s' is not available", client.address)
	}
	defer connection.Close()

	_, err = io.Copy(connection, bytes.NewReader(data))
	if err != nil {
		log.Panic(err)
	}
	return nil
}

func (server *Server) handleConnection(conn net.Conn) {
	request, err := io.ReadAll(conn)
	if err != nil {
		log.Panic(err)
	}

	if len(request) < commandLength {
		fmt.Println("Received request does not have valid format")
		return
	}

	cmdBytes := request[:commandLength]
	data := request[commandLength:]

	command := bytesToCommand(cmdBytes)

	registered := false
	for handledCommand, handler := range server.handlers {
		if handledCommand == command {
			handler(data)
			registered = true
		}
	}

	if registered == false {
		fmt.Printf("No handler registered for command '%s'", command)
	}
	conn.Close()
}

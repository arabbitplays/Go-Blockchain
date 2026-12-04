package network

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"log"
	"net"
)

const protocol = "tcp"

type Request struct {
	Command string
	Data    any
}

type Handler func([]byte) error

type Server struct {
	Address  string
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
	ln, err := net.Listen(protocol, server.Address)
	if err != nil {
		log.Panic(err)
	}
	server.listener = ln
}

func (server *Server) Listen() {
	log.Printf("Server listening on address %s", server.Address)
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

func (server *Server) SendCommand(address string, request *Request) {
	cmdBytes := commandToBytes(request.Command)
	encodedData := gobEncode(request.Data)
	requestBytes := append(cmdBytes[:], encodedData...)
	log.Printf("Sending command %s to %s", request.Command, address)
	sendData(address, requestBytes)
}

func gobEncode(data any) []byte {
	var buffer bytes.Buffer

	enc := gob.NewEncoder(&buffer)
	err := enc.Encode(data)
	if err != nil {
		log.Panic(err)
	}

	return buffer.Bytes()
}

func sendData(address string, data []byte) error {
	connection, err := net.Dial(protocol, address)
	if err != nil {
		return fmt.Errorf("Address '%s' is not available", address)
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
		log.Printf("[%s] received request with invalid format", conn.RemoteAddr())
		return
	}

	cmdBytes := request[:commandLength]
	data := request[commandLength:]

	command := bytesToCommand(cmdBytes)

	registered := false
	for handledCommand, handler := range server.handlers {
		if handledCommand == command {
			registered = true
			log.Printf("[%s] received command %s", conn.RemoteAddr(), command)
			err := handler(data)
			if err != nil {
				log.Printf("[%s] command %s failed: %v", conn.RemoteAddr(), command, err)
			}
		}
	}

	if registered == false {
		log.Printf("[%s] no handler registered for command '%s'", conn.RemoteAddr(), command)
	}
	conn.Close()
}

package network

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"example.com/blockchainApp/util"
)

const protocol = "tcp"

const maxBodyBytes = 1 << 23 // 8 MiB

type Request struct {
	Command string
	Data    any
}

var (
	ErrAddressUnavailable = errors.New("address unavailable")
)

type Handler func([]byte) error

type Server struct {
	Address           string
	handlers          map[string]Handler
	listener          net.Listener
	connectionTimeout time.Duration
}

func NewServer(address string, connectionTimeout time.Duration) *Server {
	handlers := make(map[string]Handler)
	server := Server{address, handlers, nil, connectionTimeout}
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
			if errors.Is(err, net.ErrClosed) {
				return
			}
			log.Printf("server accept error: %v", err)
			continue
		}

		defer conn.Close()
		go server.handleConnection(conn)
	}
}

func (server *Server) Stop() {
	server.listener.Close()
}

func (server *Server) SendCommand(address string, request *Request) error {
	cmdBytes := commandToBytes(request.Command)
	encodedData, err := util.GobEncode(request.Data)
	if err != nil {
		return err
	}

	requestBytes := append(cmdBytes[:], encodedData...)
	log.Printf("Sending command %s to %s", request.Command, address)
	err = server.sendData(address, requestBytes)

	return err
}

func (server *Server) sendData(address string, data []byte) error {
	connection, err := net.DialTimeout(protocol, address, server.connectionTimeout)
	if err != nil {
		return fmt.Errorf("%s: %w", address, ErrAddressUnavailable)
	}
	defer connection.Close()

	_, err = io.Copy(connection, bytes.NewReader(data))
	if err != nil {
		return err
	}
	return nil
}

func (server *Server) handleConnection(conn net.Conn) {
	request, err := readBounded(conn, maxBodyBytes)
	if err != nil {
		fmt.Printf("malformed incoming request: %v", err)
		return
	}

	if len(request) < commandLength {
		log.Printf("malformer incoming request: invalid command format, expected length %d, got %d", commandLength, len(request))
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
}

func readBounded(r io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("input exceeds maximum size of %d bytes", maxBytes)
	}
	return data, nil
}

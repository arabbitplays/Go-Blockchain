package network

import "fmt"

const commandLength = 12

func commandToBytes(cmd string) ([commandLength]byte, error) {
	var bytes [commandLength]byte
	if len(cmd) > commandLength {
		return bytes, fmt.Errorf("command %q exceeds maximum length %d", cmd, commandLength)
	}

	for i, c := range cmd {
		bytes[i] = byte(c)
	}

	return bytes, nil
}

func bytesToCommand(bytes []byte) string {
	var command []byte

	for _, b := range bytes {
		if b != 0x0 {
			command = append(command, b)
		}
	}

	return string(command)
}

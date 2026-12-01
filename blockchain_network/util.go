package blockchain_network

import "bytes"

func RemoveBytesFromList(list [][]byte, item []byte) [][]byte {
	var newList [][]byte
	for _, b := range list {
		if bytes.Compare(b, item) != 0 {
			newList = append(newList, b)
		}
	}
	return newList
}

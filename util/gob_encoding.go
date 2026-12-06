package util

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
)

func GobEncode(data any) ([]byte, error) {
	var buffer bytes.Buffer

	enc := gob.NewEncoder(&buffer)
	err := enc.Encode(data)
	if err != nil {
		typeName := typeName(data)
		return nil, fmt.Errorf("encoding %s failed: %v", typeName, err)
	}

	return buffer.Bytes(), nil
}

func GobDecode[T any](data []byte) (*T, error) {
	var result T

	decoder := gob.NewDecoder(bytes.NewReader(data))
	err := decoder.Decode(&result)
	if err != nil {
		typeName := typeName(result)
		return nil, fmt.Errorf("decoding %s failed: %v", typeName, err)
	}

	return &result, nil
}

func typeName(v any) string {
	if v == nil {
		return "<nil>"
	}

	t := reflect.TypeOf(v)
	if name := t.Name(); name != "" {
		return name
	}
	return t.String() // fallback for pointers/slices/maps, e.g. "*Block", "[]byte"
}

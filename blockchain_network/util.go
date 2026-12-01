package blockchain_network

func reverseArray[T any](arr []T) []T {
	reversed := make([]T, len(arr))
	for i, v := range arr {
		reversed[len(arr)-1-i] = v
	}
	return reversed
}

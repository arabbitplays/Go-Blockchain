package blockchain

import "crypto/sha256"

type MerkleTree struct {
	root *MerkleNode
}

type MerkleNode struct {
	left  *MerkleNode
	right *MerkleNode
	data  []byte
}

func newMerkleNode(left *MerkleNode, right *MerkleNode) *MerkleNode {
	data := append(left.data, right.data...)
	hash := sha256.Sum256(data)
	return &MerkleNode{left, right, hash[:]}
}

func newMerkleLeafNode(data []byte) *MerkleNode {
	hash := sha256.Sum256(data)
	return &MerkleNode{nil, nil, hash[:]}
}

func newMerkleTree(data [][]byte) *MerkleTree {
	if len(data) == 0 {
		return nil
	}

	if len(data) > 1 && len(data)%2 != 0 {
		data = append(data, data[len(data)-1])
	}

	var nodes []*MerkleNode
	for _, datum := range data {
		leafNode := newMerkleLeafNode(datum)
		nodes = append(nodes, leafNode)
	}

	for {
		if len(nodes) == 1 {
			break
		}

		var newNodes []*MerkleNode
		for i := 0; i < len(nodes); i += 2 {
			newNode := newMerkleNode(nodes[i], nodes[i+1])
			newNodes = append(newNodes, newNode)
		}
		nodes = newNodes
	}

	tree := MerkleTree{nodes[0]}
	return &tree
}

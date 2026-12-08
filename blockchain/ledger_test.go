package blockchain

import (
	"path/filepath"
	"testing"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

func newTestBlockchainAt(t *testing.T, dbPath string) (*Blockchain, *Block) {
	t.Helper()

	db, err := bolt.Open(dbPath, 0600, nil)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	genesis := &Block{
		Hash:   []byte("genesis"),
		Height: 0,
	}

	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte(blocksBucket))
		if err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(utxoBucket)); err != nil {
			return err
		}

		encoded, err := util.GobEncode(genesis)
		if err != nil {
			return err
		}
		if err := b.Put(genesis.Hash, encoded); err != nil {
			return err
		}

		return b.Put([]byte("l"), genesis.Hash)
	})
	if err != nil {
		db.Close()
		t.Fatalf("seed test database: %v", err)
	}

	bc := &Blockchain{db: db}
	bc.storeTip(genesis.Hash, genesis.Height)
	t.Cleanup(func() { bc.Close() })

	return bc, genesis
}

func newTestBlockchain(t *testing.T) (*Blockchain, *Block) {
	t.Helper()
	return newTestBlockchainAt(t, filepath.Join(t.TempDir(), "blocks.db"))
}

func testBlock(parent *Block, height int, hash string) *Block {
	return &Block{
		PrevBlockHash: parent.Hash,
		Hash:          []byte(hash),
		Height:        height,
	}
}

// assertTip checks both the in-memory tip and the tip persisted in the database.
func assertTip(t *testing.T, bc *Blockchain, want *Block) {
	t.Helper()

	tipHash, tipHeight := bc.tip()
	if string(tipHash) != string(want.Hash) {
		t.Errorf("in-memory tip = %q, want %q", tipHash, want.Hash)
	}
	if tipHeight != want.Height {
		t.Errorf("in-memory tipHeight = %d, want %d", tipHeight, want.Height)
	}

	last, err := bc.GetLastBlock()
	if err != nil {
		t.Fatalf("GetLastBlock: %v", err)
	}
	if string(last.Hash) != string(want.Hash) {
		t.Errorf("persisted tip = %q, want %q", last.Hash, want.Hash)
	}
	if last.Height != want.Height {
		t.Errorf("persisted tip height = %d, want %d", last.Height, want.Height)
	}
	if got := bc.GetHeight(); got != want.Height {
		t.Errorf("GetHeight() = %d, want %d", got, want.Height)
	}
}

func TestAcceptBlockUpdatesTipToLongestSubchain(t *testing.T) {
	_, genesis := newTestBlockchain(t)

	// Multiple subchains branching from genesis:
	//
	//   genesis -> a1 -> a2 -> a3
	//           \-> b1 -> b2 -> b3
	//           \-> c1
	a1 := testBlock(genesis, 1, "a1")
	a2 := testBlock(a1, 2, "a2")
	a3 := testBlock(a2, 3, "a3")

	b1 := testBlock(genesis, 1, "b1")
	b2 := testBlock(b1, 2, "b2")
	b3 := testBlock(b2, 3, "b3")

	c1 := testBlock(genesis, 1, "c1")

	order := []*Block{a1, a2, b1, b2, b3, a3, c1}
	wantTips := []*Block{a1, a2, a2, a2, b3, b3, b3}
	names := []string{
		"first block extends genesis",
		"block extends the current tip",
		"shorter competing subchain does not move the tip",
		"same-height competing subchain does not move the tip",
		"longer competing subchain moves the tip",
		"same-height fork does not move the tip",
		"stale short branch does not move the tip",
	}

	for i := range order {
		i := i
		t.Run(names[i], func(t *testing.T) {
			bc, _ := newTestBlockchain(t)
			ledger := NewLedger(bc)
			for _, block := range order[:i+1] {
				if err := ledger.AcceptBlock(block); err != nil {
					t.Fatalf("AcceptBlock(%q): %v", block.Hash, err)
				}
			}
			assertTip(t, bc, wantTips[i])
		})
	}

	t.Run("all subchain blocks are stored", func(t *testing.T) {
		bc, _ := newTestBlockchain(t)
		ledger := NewLedger(bc)
		for _, block := range order {
			if err := ledger.AcceptBlock(block); err != nil {
				t.Fatalf("AcceptBlock(%q): %v", block.Hash, err)
			}
		}

		for _, block := range order {
			if _, err := bc.GetBlock(block.Hash); err != nil {
				t.Errorf("block %q belonging to a subchain was not stored: %v", block.Hash, err)
			}
		}
	})
}

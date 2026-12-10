# Go-Blockchain 

A small blockchain/cryptocurrency prototype written in Go, based on [this tutorial](https://jeiwan.net/posts/building-blockchain-in-go-part-1/) but developed beyond the scope of the original tutorial. It implements a basic UTXO-based blockchain with local wallets, peer-to-peer node communication, block/transaction propagation, and both an interactive CLI and a JSON REST API.

## Features

- **UTXO blockchain** backed by BoltDB (`github.com/boltdb/bolt`)
- **Wallets** with ECDSA key pairs and Base58-style blockchain addresses
- **Node types**
  - `full`: syncs and validates chain data
  - `miner`: full node plus mining worker (requires a mining reward address)
- **P2P networking** over TCP for version handshake, block inventory sync, block/transaction exchange
- **Interfaces**
  - Interactive CLI console
  - REST API server

## Limitations

- The blockchain does not handle sidechains and reorganizations properly
- A block does not allow dependencies between its transactions and thus no transaction chaining
- Merkle trees exist, but no SPV nodes are implemented
- All addresses of other nodes are shared freely, which makes the network always a complete graph (which is technically not needed for the peer-to-peer to work)

## Running

Build or run directly from the repository root:

```bash
go run . [flags]
# run 'go run . --help' for usage information
```

Or build a binary:

```bash
go build -o blockchainApp .
./blockchainApp [flags]
```

### Examples

Start a full node with the interactive CLI:

```bash
go run . -nodeID 3000 -node full -api cli -seedNode localhost:3000
```

> When started with `-api cli`, the app reads commands from stdin. Type 'help' into a running CLI node to see the commands.

Start a miner node with REST API:

```bash
go run . -nodeID 3001 -node miner -api rest -restPort 8081 -seedNode localhost:3000 -miningAddress <YOUR_ADDRESS>
```
> When started with `-api rest`, the server exposes JSON endpoints (default: `http://localhost:8080`).

> Note: `-nodeID` is used as the node's P2P port in the current implementation (the node listens on `localhost:<nodeID>`). Use a numeric value when running networked nodes.

## Data & persistence

Runtime data is stored under `./data/` (per node ID), including the blockchain database and wallet/address-book files.

On startup, the node tries to open an existing blockchain DB for the given `-nodeID`. If none exists, it attempts to create one from a stored genesis DB; if that is unavailable, it creates a new blockchain and stores its genesis block as the genesis DB.


<p align="center">
  <img src="assets/logo/popcateum.png" width="350" alt="popcateum" />
</p>

## Go Popcateum

Official Golang implementation of the Popcateum protocol.

[![API Reference](https://pkg.go.dev/badge/github.com/popcateum/go-popcateum.svg)](https://pkg.go.dev/github.com/popcateum/go-popcateum)
[![Go Report Card](https://goreportcard.com/badge/github.com/popcateum/go-popcateum)](https://goreportcard.com/report/github.com/popcateum/go-popcateum)

This execution client follows Popcateum mainnet through Osaka and uses Geth v1.17.10. Its embedded beacon light client supports the Popping consensus fork at epoch 4,500. Existing Popcateum blocks, accounts and contract addresses retain their history.

## Building the source

Use Go 1.25 or newer and a C compiler. From the repository root, run

```sh
make gpop
./build/bin/gpop version
```

Use `make all` for the complete suite. To build the node for Windows x64, Linux x64/arm64 and macOS Intel/Apple Silicon, run

```sh
./build/cross-build.sh ./cmd/gpop
```

The cross-platform builds use pure Go and write to `build/bin/<os>-<arch>/`.

## Executables

| Command | Purpose |
| --- | --- |
| `gpop` | Popcateum execution node, JSON-RPC, Engine API and JavaScript console |
| `devp2p` | Execution-layer node discovery and diagnostics |
| `abigen`, `evm`, `rlpdump` | Contract bindings, EVM tooling and RLP inspection |
| `depositctl` | Verify deposit contract deployments and prepare pre-Merge deployment transactions |

## Running `gpop`

### Full node on the main Popcateum network

Point the new binary at the existing chain data and keep the node’s original sync and pruning settings. For a Maine Coon hash-based archive on macOS with the data on an external disk, run

```sh
./build/bin/gpop --datadir "/Volumes/disk_1/chain/Popcateum" \
  --syncmode full --gcmode archive --state.scheme hash \
  --authrpc.addr 127.0.0.1 --authrpc.port 9551
```

Pass the same JWT file to `poprysm beacon`. Keep a consistent pre-upgrade backup of the chain database, including the ancient store. The newer client may migrate the database when opening it. Execution peers running Maine Coon offer eth/66–68 and this version offers eth/69–72. Upgrade a second synced execution peer to provide an initial sync source. Popdisco remains the default discovery service. Operators using the optional embedded beacon light client can supply a trusted Popcateum checkpoint with `--beacon.checkpoint`.

### Mainnet fork schedule

The Popping beacon fork activates at epoch 4,500 (slot 144,000, December 9, 2026 at 08:52:18 UTC). The embedded light client switches its sync committee signature domain to fork version `0x909ca709` and continues to use the Fulu beacon and Osaka execution formats. Run Poprysm v7.3.3 or later on the consensus layer.

| Consensus epoch | Execution fork | First eligible payload timestamp (Unix seconds) |
| ---: | --- | ---: |
| 1500 | Shanghai | 1796230338 |
| 1510 | Cancun | 1796232258 |
| 1520 | Prague | 1796234178 |
| 1530 | Osaka | 1796236098 |

The chain initializes the EIP-4788 contract at Cancun and the EIP-2935, EIP-7002 and EIP-7251 contracts at Prague. Nodes apply the installation before processing transactions in the first qualifying execution block, including after missed slots. Popstar's original validator deposit and batch deposit contracts continue at `0x909ca70000000000000000000000000000000001` and `0x909ca70000000000000000000000000000000002`. The execution timestamps and blob limits are recorded in the [chain specification](params/chainspecs/popcateum.json).

## Contribution

Use `gofmt` and run the tests for affected packages before submitting a pull request.

## License

The go-popcateum library (i.e. all code outside of the `cmd` directory) is licensed under the
[GNU Lesser General Public License v3.0](https://www.gnu.org/licenses/lgpl-3.0.en.html),
also included in our repository in the `COPYING.LESSER` file.

The go-popcateum binaries (i.e. all code inside of the `cmd` directory) is licensed under the
[GNU General Public License v3.0](https://www.gnu.org/licenses/gpl-3.0.en.html), also
included in our repository in the `COPYING` file.

# binance-go-bot

An experimental trading bot written in Go. It listens to live XRP/USDT trades on Binance and uses goroutines and channels to decide, as fast as possible, when to buy and when to sell.

> **Status: experimental, not working as intended.** I built it to make the calculation and decision faster so a trade could happen within a very short time window. It did not reach that goal. I kept it because it shows how I structured a concurrent Go program and what I learned from its problems. **Do not run it with real money.**

## Concurrency model

Go's concurrency model is inspired by Communicating Sequential Processes (CSP), introduced by Tony Hoare in his 1978 paper:

C. A. R. Hoare, "Communicating Sequential Processes", *Communications of the ACM*, Vol. 21, No. 8, August 1978, pp. 666–677. https://doi.org/10.1145/359576.359585

The idea is that independent processes communicate by sending messages instead of sharing memory. In this project each stage is a goroutine, and the stages talk to each other through unbuffered channels. If you know Akka actors (Scala), the structure feels similar: a goroutine that owns its state and reacts to messages. The difference is that a Go channel is a typed queue that many goroutines can share, while an actor has a single mailbox.

## How it works

```
Binance WebSocket -> price callback -> Manage -> PlaceHub <-> OrderHub
                                                    |
                                               createorder -> Binance REST
                                                    |
                                                 MongoDB
```

1. `handlers.Start()` connects to Binance and MongoDB, starts the `Manage` goroutine and registers one `Instance`.
2. A WebSocket trade stream for `XRPUSDT` sends every price into a channel.
3. `Manage` forwards each price to the `PlaceHub` of every instance.
4. `PlaceHub` keeps the buy/sell state. In buy state it asks `OrderHub` to buy. In sell state it passes the price to `OrderHub`, which checks whether the price is more than the profit threshold above the buy price.
5. `OrderHub` builds the order and sends it back. `PlaceHub` places a limit order, waits for it to fill, saves it to MongoDB and switches state.

Concurrency tools used: goroutines, unbuffered channels, `select` in `for` loops. Not used: mutexes, `sync.WaitGroup`, buffered channels, `context`.

## What I learned

- Unbuffered channels make two goroutines wait on each other. A sell-path send can block both sides, so the program can deadlock.
- State shared between goroutines (`ordertype`, `buyprice`) needs one owner or a lock. Check with `go run -race`.
- Placing an order and polling Binance inside the loop that also receives prices makes price updates back up. Slow work belongs in its own goroutine.
- `os.Exit(0)` is not error handling. Return errors and shut down with `context`.

## Running it

Use the Binance **testnet** only. The testnet line in `handlers/client.go` is commented out, so uncomment `binance.UseTestnet = true` first, otherwise the bot talks to the live exchange.

`api_key` and `api_secret` in `handlers/client.go` are empty strings. Fill them with testnet keys locally and **never commit real keys**.

```bash
go run .
```

MongoDB must be running locally (see `mongodb/Mongodbconfig.go`).

## Author

Anurag Soni, [Github Profile](https://github.com/obsessedwithperfection)

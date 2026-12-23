# Binance Go Bot

An experimental trading bot for Binance, written in Go. I built it to explore Go concurrency and to test whether parallel calculation could make buy and sell decisions fast enough to act on very short price movements.

**Status:** experimental and archived. It did not achieve what I wanted. See [What I learned](#what-i-learned).

> **Warning:** this is a learning project. It is not financial advice and it is not meant for trading with real money.

## Goal

Make the calculation and decision steps fast enough to buy or sell a cryptocurrency within a very short time window.

## How it works

- **Goroutines:** [what runs concurrently, for example "one goroutine per symbol that reads prices" or "a worker pool for calculations"]
- **Channels:** [how data moves between stages, for example "prices go from the reader to the strategy through a channel, and orders go from the strategy to the executor through another"]
- **Strategy:** [what the bot calculates and when it decides to buy or sell]
- **Exchange:** [REST, WebSocket, or both, and whether you used a testnet]

The channel-based design is a message-passing approach, similar in spirit to the Akka actors I used earlier in Scala.

## What I learned

- Concurrency in Go: goroutines, channels, [synchronisation, such as mutexes, `sync.WaitGroup` or `select`].
- [Why it didn't work, for example "network latency to the exchange mattered more than calculation speed" or "the strategy did not produce profitable signals". Write the real reason.]
- [One lesson you would apply next time.]

## Running it

```bash
git clone https://github.com/obsessedwithperfection/binance-go-bot.git
cd binance-go-bot
go run .
```

[Check these steps work, and use the Binance testnet if possible.] API keys are read from environment variables and must never be committed.

## Author

Anurag Soni · [GitHub](https://github.com/obsessedwithperfection)

# Gold at spot

**Türkçesi: [README.tr.md](README.tr.md)**

The gold price you can have for free, live and with its history, is a futures
contract's. It stands about six dollars above spot gold, the price a broker shows.
This brings it to spot with one number a day, worked out from public data: no key, no
subscription, twelve requests and about 150 KB a day.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/week-en-dark.svg">
  <img alt="Dollars above spot gold from 21 to 28 December 2026: the contract stays between 4 and 8 dollars above, and with the day's factor it stays around zero" src="docs/img/week-en-light.svg">
</picture>

| | The contract | With the day's factor |
|---|---:|---:|
| In a typical minute | $6.06 | **$0.34** |
| In 95 of 100 minutes, at most | $6.83 | **$1.19** |
| At worst | $8.59 | **$2.16** |
| In the first five minutes after Christmas | $5.56 | **$0.14** |

How far each was from the median of eleven public sources of the spot price, over 4,909
minutes of trading recorded from 21 to 28 December 2026. The sources are Swissquote,
gold-api.com, Hyperliquid's oracle and the gold indices of eight exchanges. The factor
is read from four of those indices, so the other seven sources were also taken alone:
$0.33 in a typical minute and $1.16 in 95 of 100, much the same.

The method was written for the gold chart of [Trader](https://github.com/ysabanci/trader)
and runs there ([see it live](https://trader.yigitsabanci.com/demo?lang=en)).

## The problem

Binance's XAUUSDT contract makes a good gold chart. It costs nothing, it streams, it
has a history, and its candles have the shape of the real market's. But it is a
perpetual future priced in USDT, and what traders pay for it drifts away from gold's
own price. Mark yesterday's high on it, place the order at a broker, and the order is
six dollars off.

Taking six dollars off the chart would not last:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/year-en-dark.svg">
  <img alt="The contract above spot gold day by day over its first year: between 0.40 percent above and 0.12 percent below, 0.15 percent above at the end" src="docs/img/year-en-light.svg">
</picture>

In its first year the contract stood anywhere between 0.40% above spot and 0.12% below
it, and the gap typically changes by $0.85 from one day to the next.

Drawing another price does not work either. The free spot prices are a single quote
with no history. The exchanges' gold indices do have one, but they make poor candles:
over 55 days the price gaps on the contract's 15-minute candles agreed with COMEX's 95
times in 100, those on an index's only 73.

## The idea

Take the shape from the contract and the level from the indices.

An exchange that lists a gold contract also publishes an index, which is what it takes
spot gold to be worth. Once a day the contract is compared with four of these:

```mermaid
flowchart TB
  I["Gold indices<br/>Kraken, Binance,<br/>Bybit, OKX"] --> R
  U["USDT in dollars<br/>Coinbase"] --> R
  C["The contract<br/>Binance XAUUSDT"] --> R["Last 16 open quarter hours<br/>index ÷ contract"]
  R -->|"the median"| F["One factor<br/>for the whole day"]
  F --> P["Every candle and live price<br/>× factor"]
  C --> P
```

1. Gold's trading day ends at 17:00 New York. Going back from there, take the last 16
   quarter hours in which it was open.
2. In each of them, divide each index by the contract. Binance's, Bybit's and OKX's are
   in USDT, so they are turned into dollars first.
3. The median of an index's 16 ratios is its answer, and the median of the four answers
   is the factor. For 28 December 2026 it was 0.998501.
4. Multiply every price of the next trading day by it, candles and live ones alike:
   3606.06 becomes 3600.65.

**Why once a day.** With one factor for the whole day a candle keeps its shape, and
nothing already drawn moves. A factor that followed the indices minute by minute would
stay closer to spot, but it would redraw the chart under its reader.

**Why medians.** One odd quarter hour, or one exchange that is wrong or silent, hardly
moves the result.

## The day that ended early

The first step asks when gold was open, and a clock does not know that.

On 24 December gold stopped trading at 13:45 New York, a little over three hours early.
From then on the indices stood still while the contract traded on, with nothing to hold
it, and moved almost three dollars. The last four hours by the clock measure that
wandering, and all of the next trading day would have been $2.83 off.

A list of half days would have to be kept by hand, year after year. The indices give it
away themselves:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/eve-en-dark.svg">
  <img alt="How much the indices moved in each quarter hour of 24 December: 7 to 31 ten-thousandths until 13:45 New York, under 4 after it. The last four hours gold traded leave the next day 0.19 dollars off, the last four by the clock 2.83 dollars" src="docs/img/eve-en-light.svg">
</picture>

So a quarter hour counts as open when they moved by 5 ten-thousandths or more, read
together with the quarter hours on either side of it. Over the recorded week that was
right for all 617 of them.

## When something is missing

- Two of the four indices are enough.
- With fewer, or when a factor is more than 0.6% away from the day before's, it tries
  again every minute for 50 minutes. (The largest real change of the year was 0.34%.)
  Gold pauses for the hour after 17:00, so there is time before anyone trades on it.
- After that the day before's factor stands in, for the whole day. That costs about a
  dollar.
- Every new factor is given to the program to save, so that a restart shows the same
  prices.

## Where it stops

- One number a day cannot follow what happens within the day. On 24 December the
  corrected price had slipped to $1.67 below spot by the close.
- The comparison covers one week, and a quiet one. The recording goes on until
  mid-January 2027, over the New Year's closure.
- The older days in `days.txt` rest on fewer indices: Binance's alone until May 2026,
  Bybit's from then on, Kraken's from August, OKX's from 18 December.
- It gives a chart its level. It is not a price anyone will deal at.
- The addresses are the exchanges' own. Each has its terms, and some do not answer
  every country: Binance does not answer the United States.

## Running it

Go 1.26, and nothing else to install.

```sh
go run ./cmd/goldspot                    # the contract now, the day's factor, spot
go run ./cmd/goldspot -day 2026-12-28    # what that day's factor was read from
go run ./cmd/goldspot -table             # the whole year again, in about a minute
go run ./measure                         # the table above, and the pictures
go test ./...                            # without the internet
```

```
$ go run ./cmd/goldspot -day 2026-12-28
2026-12-28 opens Sun 27 Dec 22:00 UTC
read from  Thu 24 Dec 14:45 to Thu 24 Dec 18:45
left out   13 quarter hours after it: open by the calendar, but gold stood still
binance    ×0.998505
bybit      ×0.998649
kraken     ×0.998498
okx        ×0.998490
factor     ×0.998501
```

In a program:

```go
days := goldspot.New()             // the year in days.txt
go days.Run(ctx, save)             // then each day as it opens
days.Price(time.Now(), 3606.06)    // 3600.65
```

- [`factor.go`](factor.go): the method, from which quarter hours were open to the medians
- [`sources.go`](sources.go): the six addresses, and how each one is read
- [`calendar.go`](calendar.go): gold's trading day, 17:00 to 17:00 New York
- [`run.go`](run.go): each day as it opens, and what stands in when it cannot be worked out
- [`days.txt`](days.txt): every day's factor since the contract's first, 12 December 2025
- [`measure/`](measure): the recorded week, the table and the pictures

The recording holds only what was worked out from the sources, the ratio of spot to the
contract for every minute. The exchanges' own prices are not in it.

## Rights

© 2026 Yiğit Sabancı. All rights reserved. The code is published to be read and
reviewed; using it takes written permission. See [LICENSE](LICENSE).

- One factor a day brings Binance's gold contract to spot: the median of what four
  exchanges' public gold indices were to it over the last four hours gold was open.
  `days.txt` holds every day since the contract's first, and `Run` adds each new one as
  it opens.
- Days that end early need no calendar. The indices stop moving when gold does, and
  those hours are left out.
- `goldspot` shows gold at spot now, what a day's factor was read from, or the whole
  year worked out again.

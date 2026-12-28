# Changelog

Versions follow [Semantic Versioning](https://semver.org) and are given at
milestones only: each milestone is a minor version (a major one for a
breaking change), a tag and a GitHub release. Changes collect in changelog.d/
and appear in the next milestone's notes (`./changelog.sh release`).

## Unreleased

Collected in [changelog.d/](changelog.d/), one file per change, until the
next milestone: `./changelog.sh show` prints them as they will read here.

## v1.0.0 — Gold at spot (2026-12-28)

- One factor a day brings Binance's gold contract to spot: the median of what four
  exchanges' public gold indices were to it over the last four hours gold was open.
  `days.txt` holds every day since the contract's first, and `Run` adds each new one as
  it opens.
- Days that end early need no calendar. The indices stop moving when gold does, and
  those hours are left out.
- `goldspot` shows gold at spot now, what a day's factor was read from, or the whole
  year worked out again.
- The method measured minute by minute against eleven public sources of spot gold over
  a week with Christmas in it: $0.34 off in a typical minute, where the contract is
  $6.06. The recording is in `measure/`, with the program that makes the README's table
  and pictures from it.


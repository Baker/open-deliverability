---
name: verify-listing-history
description: Prove that a blocklist listing stays open when a later check finds the block again after a single clean result, and that two clean checks end it at the earlier one. Use when changing actions/listings.go, blocklist check history, or the monitor listing timeline.
---

# Verify listing history

A sender looks at a monitor and trusts the listing timeline. One clean answer is not a delisting when a later check finds the block again. Two clean answers end the listing at the earlier of the two. Getting this wrong tells someone they are clear while the list still blocks them, or that the block ended later than the checks show.

## Run

From the repo root:

```bash
go test -race ./.cursor/skills/verify-listing-history -count=1
```

The test is `TestListingHistory` in `check_test.go`. It calls `actions.Listings` on the real function. A passing run prints how many histories it checked. A failing run prints the history and the listings it got against the listings the property allows. Read that history as a sequence of checks before changing the property.

Go is the language of `actions.listings.go`, and this property is every ordered history inside a bound, not a race between processes. The check runs the function. It does not keep a second model of the sweeps in a model checker.

## Property

One clean check does not finish a block if a later check finds it again. Two clean checks finish it at the earlier clean check. An error check changes nothing. Answers less than a minute apart are one check, and a listed answer in that check wins over a clean one.

`specified` in `check_test.go` is that property. `actions.Listings` is the code. The test fails when they disagree.

## What a failure means

A failure on the current `actions/listings.go` is a bug in the product or a mistake in `specified`. Read `Listings`, `finishSweep`, and `(*sweep).add` in `actions/listings.go` before deciding which. The comments there say one clean check is not a delisting because the next check often finds the same block, and a second clean check ends it at the time of the first. A history that matches those comments and fails the test is a product bug. Report the history in those words. Do not weaken `specified` to match a surprise, and do not change `actions/listings.go` unless the person who asked wants that bug fixed.

A failure after an intentional change to the timeline is a modeling update only when the new behavior is what the monitor should show. Update `specified`, say what the timeline does now, and move the sync commit only after this test passes on that code.

## Scope

Checked: every history of at most five checks. Each check is Zen or DBL, one of listed, clean, or error, and, after the first check, 30 seconds, 1 minute, or 2 minutes later. One minute is the sweep boundary in `sweepGap`. Histories go in `checked_at` order, which is the order `Monitors/Show` loads.

Not checked: DNS return codes, disabled lists, note text, more than two lists, histories longer than five checks, and any ordering other than `checked_at`. A pass does not say those are correct.

## Coverage

| Code | What the check covers |
| --- | --- |
| `actions/listings.go` `Listings` | The timeline returned for a check history |
| `actions/listings.go` `finishSweep` | When a sweep opens, cancels, or ends a listing |
| `actions/listings.go` `(*sweep).add` | Which answer inside one sweep counts |
| `actions/listings.go` `newSweep` | The list a sweep belongs to |

Sync commit: `8ccc409c719e2aa820df698be7538ddb7d167c83`

That commit is the last one at which this check was confirmed to describe the functions above. When `actions/listings.go` differs from that commit, read the diff before trusting a pass. Move the sync commit forward only after the new code and `specified` still describe the same timeline, and the test has passed on that commit.

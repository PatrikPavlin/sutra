<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## What changed and why

Closes #511

The Rust server ignored `margin_mode` and `loan`, so the `margin orders` contract tests were skipped for it. It now has the same refusals as the Bun server, and the group runs without skips.

**Changes**

- `BAD_REQUEST` for `market: "margin"` without `margin_mode`, and for `margin_mode` or `loan` with any other market. This holds for `orders.place`, `orders.propose`, `orders.cancel`, `orders.cancelAll`, `account.orders` and `account.myTrades`, also over the GET routes.
- `market.info` reports `margin_modes` and `margin_loans`. They are always empty, because the Rust server places no margin orders.
- The `skipIf` on the group is gone. The CI job `rust-server` already runs the `trading` file, so it needs no change.

**`isolated` on a paper account**

With a valid `margin_mode`, both servers answer the same on a paper account: `NO_PROVIDER` for `cross` and `isolated` alike, because the demo provider serves no margin market. So `isolated` isn't refused with `NOT_SUPPORTED` there, on either server. I compared the answers of both for every command above and left this as it is.

## How it was checked

- Contract tests against the release build of the Rust server, all groups of the CI job: 177 pass, 3 skipped, none of them in `margin orders`. The `trading` file on the Bun server: 19 pass, 2 skipped, as before.
- New unit test for the order fields. One existing test proposed a margin order without `margin_mode`, so I added the mode to its input. `cargo fmt --check`, `cargo clippy` and `cargo test` pass (270 tests).
- `bun run lint`, `bun run typecheck` and `bun run contracts:check` pass.

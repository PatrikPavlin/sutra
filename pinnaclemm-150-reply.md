Both points checked.

**Silent drop during recovery:** right. Recovery now logs a warning with the order's ID, symbol, price and quantity when it skips an order that cannot be booked.

**Cancel while an order is being added in `LockFreeOrderBook`:** this race was there before this PR and is not about order validation, so I left it out here. It needs its own fix and a concurrency test.

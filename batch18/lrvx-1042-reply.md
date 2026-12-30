You are right on both points, thanks for the exact cases. Fixed in this push.

1. `repair(path, validation)` now does the same as `repair(path)`: it always starts with a full validation and does not use the numbers from the argument. The header file and `validator.md` say so.
2. `keepHeader` uses `<=`. With the damaged last trade, a read by time gives 999 events before and after the repair.

New tests:

- your two cases, plus the `verify_timestamps = false` one on a header that was never filled in
- a wrong size that skips three frames (`FrameCrcMismatch`)
- a frame that reaches past the end of the data (`FrameTruncated`)
- a block that does not decompress (`BlockDecompressionFailed`)

I took out each fix and each of the three types in turn, and every time at least one of the new tests failed.

One existing test had to change: `RepairNamesTheFileInEveryError` gave the repair an invented validation result to reach its error messages. It now repairs the files themselves, so for an empty file and for a directory it expects "Still wrong after the repair: Cannot read segment header", still with the file name. A new test with a read-only file covers "Cannot open file for writing".

---
name: Unit Test
description: Create unit test for Serina chess engine. Use this whenever asked to write, review unit test or generate unit test data
---

# Instructions

## Rules

1. Keep the test setup consistence with the already setup
2. Cover all path (happy path and fail path) of functions. If some path
   cannot be simulated (test environment not supported, path cannot reach in reality,...),
   that path can be skipped.
3. For numeric test data, use boundary value technique
4. Numeric data should be realistic, not some beauty number
5. The assertion should ensure business rule cover
6. If the source code problem occurs, the test must reflect it
   (the test must exists and fail), not skipping or bending the test case to
   match the source (unless it's intended behavior)
7. If test case failed because of source code problem, do **NOT** modify the
   source code, just report it in this form:

| Issue      | Description            | Location                  |
| ---------- | ---------------------- | ------------------------- |
| Issue name | Description of problem | File name and line number |

If the problem is from the test case setup,
then fix it

## Notes

- Intended behaviors are recorded in comments or docs

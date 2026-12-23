# Rewrite Without Ruin: companion code

This is the code for *Rewrite Without Ruin: Moving Legacy Systems to Go Without Breaking Production*, a book in progress. Every Go listing in the book comes from this repository and is tested here.

## What you need

- **Go 1.22 or later.** The code is tested with Go 1.23.4 and Go 1.27.3.
- **bash.** On Windows, use WSL and install Go inside it.

## Quick start

```bash
git clone https://github.com/djersoft/rewrite-without-ruin.git
cd rewrite-without-ruin
go test -race ./...
```

## Layout

| Folder | Book chapter |
|---|---|
| `ch01` | 1. Why Big Migrations Fail |
| `ch02` | 2. Should You Migrate at All? |
| `ch03` | 3. Reading the Old System |
| `ch04` | 4. Characterization Tests |
| `ch05` | 5. Laying Out a Go Project Next to Legacy Code |
| `ch06` | 6. Fixed-Width Files, EBCDIC and Packed Decimal |
| `ch07` | 7. Sharing a Legacy Database Safely |
| `ch08` | 8. Bridges |
| `ch09` | 9. The Strangler Pattern With a Go Reverse Proxy |
| `ch10` | 10. Branch by Abstraction |
| `ch11` | 11. Parallel Runs and Shadow Traffic |
| `ch12` | 12. Moving Data |
| `ch13` | 13. Feature Flags and Gradual Cutover |
| `ch14` | 14. Replacing Nightly Batch Jobs |
| `ch15` | 15. Numbers |
| `ch16` | 16. Dates |
| `ch17` | 17. Strings |
| `ch18` | 18. The Bugs Users Depend On |
| `ch19` | 19. Observability for Two Systems at Once |
| `ch20` | 20. Performance |
| `ch21` | 21. Cutover Day |
| `ch22` | 22. Turning Off the Old System for Good |
| `ch23` | 23. People |
| `ch24` | 24. Capstone |
| `typemap` | Appendix B: COBOL to Go types |
| `solutions` | Appendix D: answers to the exercises |

Chapter 25 has no code. The answers that need a database are in `ch07`.

## The database tests

The Chapter 7 tests need PostgreSQL, and `go test ./...` skips them without it. With Docker running, this starts throwaway PostgreSQL 17 and 18 containers, tests against both, and removes them:

```bash
bash ch07/run-tests.sh
CHAPTER=ch12 bash ch07/run-tests.sh
CHAPTER=ch13 bash ch07/run-tests.sh
```

They use pgx v5.7.2, the PostgreSQL driver for Go. Apart from that and `golang.org/x/text`, which one of the answers uses, everything is in the standard library.

## The COBOL programs

A `legacy` folder holds the old program for that chapter, along with output it really produced. The Go tests compare against that output, so you don't need a COBOL compiler to run them. The programs were compiled with GnuCOBOL 3.1.2. To run one yourself on Ubuntu:

```bash
sudo apt install gnucobol3
cd ch03/legacy
mkdir -p /tmp/billcalc
cobc -x -o /tmp/billcalc/billcalc BILLCALC.cbl
cp readings.txt /tmp/billcalc/READINGS
cd /tmp/billcalc && ./billcalc && cat BILLS
```

`ch06/legacy/CUSTGEN.cbl` has to be compiled with `-fsign=EBCDIC`. It writes `custmast.dat` the way a mainframe would, and `custlist.txt` (Latin-1 text) with the same values. `codepages.txt` was made with `iconv`.

`typemap/legacy/run.sh` and `ch24/legacy/run.sh` compile their programs and make their files again.

`ch10/legacy/make-cases.sh` compiles `FEECALC.cbl` and records its answers. If `cobc` is installed, the Chapter 10 tests also run the real program.

## About this repository

- The code is published under the MIT license (see `LICENSE`). The book's text is not included and is not covered by that license.
- Corrections are best reported as an issue.
- This is teaching code, not a production library. It isn't legal, accounting, tax or compliance advice.

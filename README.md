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
| `ch03` | 3. Reading the Old System (includes the COBOL program, `ch03/legacy`, which hasn't been compiled) |

More folders are added as chapters are written.

## About this repository

- The code is published under the MIT license (see `LICENSE`). The book's text is not included and is not covered by that license.
- Corrections are best reported as an issue.
- This is teaching code, not a production library. It isn't legal, accounting, tax or compliance advice.

#!/bin/bash
# Makes cases.txt, and results.txt with the real COBOL program (needs
# GnuCOBOL). Columns: amount in cents, rate x 10,000, days.
cd "$(dirname "$0")" || exit 1
awk 'BEGIN {
  srand(15)
  for (i = 0; i < 6000; i++) {
    a = int(rand() * 1000000); if (i % 4 == 0) a = -a
    if (i % 10 == 0) a = int(a / 100) * 100 # whole dollars
    r = (i % 3 == 0) ? 150 : int(rand() * 20000)
    printf "%s%07d%05d%02d\n", a < 0 ? "-" : "+", a < 0 ? -a : a, r,
      1 + int(rand() * 30)
  }
}' > cases.txt
tmp=$(mktemp -d)
cobc -x -o "$tmp/rounds" ROUNDS.cbl && "$tmp/rounds" < cases.txt > results.txt
cobc -x -o "$tmp/thirds" THIRDS.cbl && "$tmp/thirds" > thirds.txt
rm -r "$tmp"

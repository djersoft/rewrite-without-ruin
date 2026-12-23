#!/bin/bash
# Makes meters.txt, and the output of the real COBOL programs (needs
# GnuCOBOL). 1,400 old meters have a plain number, 500 newer ones start
# with a K, and somebody typed 100 of those with a small letter.
cd "$(dirname "$0")" || exit 1
awk 'BEGIN {
  srand(17)
  while (n < 2000) {
    if (n < 1400) s = sprintf("%07d", rand() * 9999999)
    else s = sprintf("%s%04d-%d", n < 1900 ? "K" : "k", rand() * 9999, n % 10)
    if (!(s in seen)) { seen[s] = 1; n++; print rand() "\t" s }
  }
}' | LC_ALL=C sort | cut -f2 > meters.txt
tmp=$(mktemp -d)
cobc -x -o "$tmp/metsort" METSORT.cbl && "$tmp/metsort"
cobc -x -o "$tmp/names" NAMES.cbl && "$tmp/names" > names.txt
rm -r "$tmp"
rm -f sortwork

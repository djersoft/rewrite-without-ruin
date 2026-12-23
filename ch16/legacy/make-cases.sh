#!/bin/bash
# Makes cases.txt, and results.txt with the real COBOL program (needs
# GnuCOBOL). Columns: billed and paid, both as YYMMDD.
cd "$(dirname "$0")" || exit 1
awk 'BEGIN {
  n = split("10 25 45 120 400", later)
  noon = mktime("2025 01 01 12 00 00", 1)
  for (d = 0; d < 2922; d++)
    for (i = 1; i <= n; i++)
      print strftime("%y%m%d", noon + d * 86400, 1) \
        strftime("%y%m%d", noon + (d + later[i]) * 86400, 1)
}' > cases.txt
tmp=$(mktemp -d)
cobc -x -o "$tmp/duedate" DUEDATE.cbl && "$tmp/duedate" < cases.txt > results.txt
rm -r "$tmp"

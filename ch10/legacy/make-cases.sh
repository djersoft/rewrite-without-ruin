#!/bin/bash
# Makes cases.txt, and then fees.txt and feelog.txt by running the real
# program. Needs GnuCOBOL. Usage: bash make-cases.sh
set -e
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
cobc -x -o "$tmp/feecalc" "$here/FEECALC.cbl"

awk 'BEGIN {
    srand(10)
    split("0 15 16 45 60 61 999", days, " ")
    split("0 1 499 500 501 3999 4000 6666 6667 9999 10000 123457", b, " ")
    split("999999 1000000 1000001 1666666 1666667 9999999 999999999",
        more, " ")
    for (i = 1; i <= 7; i++) b[12 + i] = more[i]
    n = 0
    for (c = 1; c <= 4; c++)
        for (d = 1; d <= 7; d++)
            for (i = 1; i <= 19; i++) line(c, days[d], b[i])
    while (n < 2000)
        line(1 + int(rand() * 3), int(rand() * 120),
            int(rand() * 60000))
}
function line(c, d, bal) {
    n++
    printf "%s%07d%s%03d%09d\n", (n % 2 ? "Q" : "C"), 40000 + n,
        substr("RCSX", c, 1), d, bal
}' > "$here/cases.txt"

cd "$tmp"
./feecalc < "$here/cases.txt" > "$here/fees.txt"
mv FEELOG "$here/feelog.txt"
wc -l "$here"/*.txt

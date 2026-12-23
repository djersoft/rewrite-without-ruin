#!/bin/bash
# Makes three months of nights with the real COBOL programs. The rates
# change on April 1, so from then on it's a changed BILLCALC, as it
# would be in real life. Needs GnuCOBOL and Go. Usage: bash run.sh
set -e
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT

(cd "$here/../.." && go run ./ch24/makenights) > "$here/readings.txt"

sed -e 's/= 12 +/= 12.40 +/' -e 's/0\.0042/0.0044/' \
    -e 's/0\.0065/0.0069/' -e 's/= 25 +/= 26 +/' \
    -e 's/0\.0037/0.0039/' \
    "$here/../../ch03/legacy/BILLCALC.cbl" > "$here/BILLCALC-APRIL.cbl"
cobc -x -o "$tmp/march" "$here/../../ch03/legacy/BILLCALC.cbl"
cobc -x -o "$tmp/april" "$here/BILLCALC-APRIL.cbl"
cobc -x -o "$tmp/report" "$here/../../ch04/legacy/BILLRPT.cbl"

cd "$tmp"
: > "$here/bills.txt"
: > "$here/reports.txt"
for day in $(grep '^=' "$here/readings.txt" | cut -c2-); do
    awk -v d="=$day" '/^=/ { on = ($0 == d); next } on' \
        "$here/readings.txt" > READINGS
    if [[ $day < 2027-04-01 ]]; then ./march; else ./april; fi
    ./report
    { echo "=$day"; cat BILLS; } >> "$here/bills.txt"
    { echo "=$day"; cat REPORT; } >> "$here/reports.txt"
done
wc "$here"/*.txt

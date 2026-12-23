#!/bin/bash
# Makes fields.dat and sizes.txt with the real program. Needs GnuCOBOL.
set -e
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
cobc -x -fsign=EBCDIC -o "$tmp/fields" "$here/FIELDS.cbl"
cd "$tmp"
./fields > "$here/sizes.txt"
mv FIELDS "$here/fields.dat"

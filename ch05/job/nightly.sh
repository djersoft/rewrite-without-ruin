#!/bin/bash
# usage: nightly.sh DIRECTORY OLD-PROGRAM NEW-PROGRAM
# Runs the old step, then the new one beside it. Only the old one
# decides whether the job has worked.
old=$(realpath "$2")
new=$(realpath "$3")
cd "$1" || exit 1

"$old" || exit $?

rm -f BILLS.NEW BILLS.NEW.run
if timeout 10m "$new" -in READINGS -out BILLS.NEW 2> NEW.log; then
    n=$(diff BILLS BILLS.NEW | grep -c '^>')
    echo "new program: finished, $n bills differ"
else
    echo "new program: FAILED, see NEW.log"
fi
exit 0

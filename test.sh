#!/bin/sh
# Runs the package's tests with coverage: ./test.sh [binx test arguments]
#
# Every line must run (100%). The tests start their own provider on ports
# 26500 to 26599 of this computer, and never reach the internet.
set -eu
cd "$(dirname "$0")"

# A token kept fresh depends on which process runs first: 20 other orders,
# with a clock that starts at 0.
binx test --seeds 20 tests/fresh_test.bx

binx test --coverage --min 100 "$@"

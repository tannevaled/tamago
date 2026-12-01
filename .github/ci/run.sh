#!/bin/sh
# Runs the ci command (main.go) or its tests from its own module: ./run.sh fmt,
# ./run.sh test -el 1 -cpu max, ./run.sh selftest. No logic here.
cd "$(dirname "$0")" || exit 1

if [ "$1" = selftest ]; then
	exec go test .
fi

exec go run . "$@"

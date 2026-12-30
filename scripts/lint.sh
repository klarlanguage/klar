#!/usr/bin/env bash
go fix ./...
golangci-lint run --fix "$@" &
go vet -composites=false ./...
# TODO: Pass --fix once 'composites' can be excluded
"$(dirname "$(realpath "$0")")/gopls_check.sh"

wait
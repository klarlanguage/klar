#!/usr/bin/env sh

# Overwrite old map to prevent errors
echo 'package klarerrs; var ErrorCodeMap = map[string]Code{}' > code_map.go
go run ./codemapgen
go fmt ./code_map.go > /dev/null

#!/bin/bash
export GOPATH=/home/aldinal21/go
export PATH=$GOPATH/bin:$PATH
go build -o /dev/null ./cmd/web/ 2>&1
echo "BUILD_EXIT: $?"

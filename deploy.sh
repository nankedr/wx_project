#!/bin/bash
if [ ! -d "output" ]; then
    mkdir output
fi
rm -f output/app
cp run.sh output/
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o output/app main.go

scp output/* root@106.52.198.182:/root/wx_project

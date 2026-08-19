#!/bin/bash
echo "Building vcd-converter-cli binaries for all platforms..."

mkdir -p dist

echo "[1/5] Building Windows (x86_64)..."
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-windows-amd64.exe main.go

echo "[2/5] Building Linux (x86_64 HPC/Server)..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-linux-amd64 main.go

echo "[3/5] Building Linux (ARM64)..."
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-linux-arm64 main.go

echo "[4/5] Building macOS (Apple Silicon M1/M2/M3)..."
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-darwin-arm64 main.go

echo "[5/5] Building macOS (Intel x86_64)..."
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-darwin-amd64 main.go

echo ""
echo "All binaries successfully built in packages/vcd-converter-cli/dist/!"
ls -lh dist

@echo off
echo Building vcd-converter-cli binaries for all platforms...

if not exist "dist" mkdir dist

echo [1/5] Building Windows (x86_64)...
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o dist/vcd-converter-windows-amd64.exe main.go

echo [2/5] Building Linux (x86_64 HPC/Server)...
set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o dist/vcd-converter-linux-amd64 main.go

echo [3/5] Building Linux (ARM64)...
set GOOS=linux
set GOARCH=arm64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o dist/vcd-converter-linux-arm64 main.go

echo [4/5] Building macOS (Apple Silicon M1/M2/M3)...
set GOOS=darwin
set GOARCH=arm64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o dist/vcd-converter-darwin-arm64 main.go

echo [5/5] Building macOS (Intel x86_64)...
set GOOS=darwin
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o dist/vcd-converter-darwin-amd64 main.go

echo.
echo All binaries successfully built in packages/vcd-converter-cli/dist/!
dir dist

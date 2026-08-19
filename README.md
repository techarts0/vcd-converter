# `vcd-converter-cli`

> High-speed, zero-dependency CLI tool for converting massive IEEE 1364 VCD trace files (4GB+) into compact **Tangram Waveform v1 (`.twv`)** binary files.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Specification: TWV v1](https://img.shields.io/badge/Format-TWV%20v1.0-green.svg)](SPECIFICATION.md)
[![Live Demo](https://img.shields.io/badge/Live%20Demo-tangram.techarts.cn%2Fwave-8a2be2.svg)](https://tangram.techarts.cn/wave)

---

## 🌐 Live Web Viewer Demo

You can inspect, drag-and-drop, and interactively explore `.twv` and `.vcd` files directly in your web browser with zero installation:  
👉 **[https://tangram.techarts.cn/wave](https://tangram.techarts.cn/wave)**

---

## ⚡ Highlights

- **25x ~ 100x Lossless Compression**: Converts a 1GB VCD file down to ~38MB without losing a single delta transition.
- **Fast Execution**: Written in pure Go with custom fast-path symbol hashing and zero heap allocations during trace scanning.
- **Zero Dependencies**: Pure static single binary (`CGO_ENABLED=0`) with no glibc / dynamic library requirements.
- **Standardized Format**: Fully documented open binary format specification in [SPECIFICATION.md](SPECIFICATION.md).

---

## 🚀 Quick Usage

```bash
# Basic conversion (generates trace.twv)
./vcd-converter trace.vcd

# Custom output path
./vcd-converter -o custom_output.twv trace.vcd
```

---

## 🛠️ Cross-Compilation Instructions

### 1. Windows (PowerShell / CMD)
```cmd
build.bat
```

### 2. Linux & macOS (Bash)
```bash
chmod +x build.sh
./build.sh
```

---

## 🖥️ Manual Go Build Commands

#### Linux Server (HPC / EDA Simulation Server x86_64)
```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-linux-amd64 main.go
```

#### Windows (64-bit)
```cmd
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w" -o dist/vcd-converter-windows-amd64.exe main.go
```

#### macOS Apple Silicon (M1 / M2 / M3 / M4)
```bash
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-darwin-arm64 main.go
```

#### macOS Intel
```bash
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-darwin-amd64 main.go
```

#### Linux ARM64 (Ampere / Graviton)
```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vcd-converter-linux-arm64 main.go
```

---

## 📄 License & Open Standard

Distributed under the [MIT License](LICENSE).  
Full binary format technical specification is available at [SPECIFICATION.md](SPECIFICATION.md).

# TWV (Tangram Waveform) Binary Format Specification

**Version**: 1.0 (Production)  
**Status**: Open Standard  
**License**: MIT  
**Authors**: Tangram EDA Architecture Team  

---

## 1. Overview

**TWV (Tangram Waveform)** is an open, high-density, random-accessible binary trace format designed for ultra-fast web and desktop digital waveform visualization. 

Compared to legacy IEEE 1364 VCD text files, TWV achieves **25x ~ 100x lossless compression** and **100x faster seek times** by exploiting the physical timing and structural characteristics of digital circuits:
1. **Delta Timestamps with Tagged-RLE LEB128 Varints** (eliminates timing redundancy with zero byte collisions).
2. **Dedicated Clock / Toggle Sequence Opcodes** (compresses tens of thousands of clock cycles into 2~3 bytes).
3. **XOR Bitmask Delta Encoding for Multi-Bit Buses** (compresses sequential counter/address bus transitions by over 75%).
4. **4-State Logic Packing** (2-bit packing per 1-bit sample: `00=0`, `01=1`, `10=X`, `11=Z`).
5. **Direct Directory Offset Table** (enables instant selective loading of individual signals without scanning the entire file).

---

## 2. File Layout Architecture

```
+-------------------------------------------------------------+
| Header Block (Fixed 32 Bytes)                               |
+-------------------------------------------------------------+
| Signal 0 Payload: [Times Stream] [Values Stream] [Pool]     |
| Signal 1 Payload: [Times Stream] [Values Stream] [Pool]     |
| ...                                                         |
| Signal N Payload: [Times Stream] [Values Stream] [Pool]     |
+-------------------------------------------------------------+
| Directory Block (Signal Metadata & Absolute Seek Offsets)    |
+-------------------------------------------------------------+
```

---

## 3. Header Block Specification (32 Bytes, Little-Endian)

| Offset (Bytes) | Field Name | Type | Description |
|---|---|---|---|
| `0..3` | `Magic` | `char[4]` | Must be ASCII `"TTWV"` (`0x54, 0x54, 0x57, 0x56`) |
| `4..5` | `Version` | `uint16` | Format version. Currently `1` |
| `6..7` | `Flags` | `uint16` | Compression flags. Currently `0` |
| `8..9` | `NumSignals` | `uint16` | Total count of recorded signals ($N$) |
| `10..13` | `DirectoryOffset`| `uint32` | Absolute byte offset to Directory Block |
| `14..15` | `Reserved` | `uint16` | Reserved for alignment (`0x0000`) |
| `16..23` | `SimulationTime` | `float64` | Maximum simulation timestamp in nanoseconds |
| `24..31` | `Reserved` | `uint64` | Reserved for future streaming extensions |

---

## 4. Directory Block Specification

The Directory Block begins at `DirectoryOffset`. It contains $N$ consecutive entries.

Each entry has a 33-byte fixed header followed by the variable-length Signal Path string:

```
+-------------------------------------------------------------+
| PathLen (uint16)         | Width (uint16)                   |
| SigType (uint8: 0=1-bit, 1=Bus)                             |
| NumTransitions (uint32)                                     |
| TimesOffset (uint32)     | TimesByteLen (uint32)            |
| ValuesOffset (uint32)    | ValuesByteLen (uint32)           |
| PoolOffset (uint32)      | PoolByteLen (uint32)             |
+-------------------------------------------------------------+
| SignalPath String (UTF-8, length = PathLen)                 |
+-------------------------------------------------------------+
```

---

## 5. Compression & Stream Encodings

### 5.1 LEB128 Unsigned Varint
Standard unsigned Little-Endian Base 128 integer encoding. Each byte carries 7 bits of data with bit 7 indicating continuation.

### 5.2 Timestamps Stream (Delta + Tagged-RLE)
- Let $\Delta t_i = t_i - t_{i-1}$ ($t_0 \ge 0$).
- If run length $R \ge 3$:
  - Emit `writeVarint((Δt * 2) + 1)` (Lowest bit `1` indicates run)
  - Emit `writeVarint(R)`
- Else ($R < 3$):
  - Emit `writeVarint(Δt * 2)` (Lowest bit `0` indicates single transition)

### 5.3 1-bit Signal Values Stream
- **Clock Toggle Opcode (`0xa0 | startVal`)**: When alternating `0 -> 1 -> 0 -> 1` is detected ($\ge 6$ samples), emit `0xa0 | startVal` followed by `writeVarint(count)`.
- **Constant Run Opcode (`0xc0 | val`)**: When identical value repeats ($\ge 4$ samples), emit `0xc0 | val` followed by `writeVarint(count)`.
- **Literal 4-Sample Byte (`(count - 1) & 0x03`)**: 2 bits per sample packed into single byte.

### 5.4 Multi-Bit Bus Values Stream (XOR Delta + Tagged-RLE)
- Let $\Delta_{\text{xor}} = \text{Val}_i \oplus \text{Val}_{i-1}$ ($\text{Val}_{-1} = 0$).
- If run length $R \ge 3$:
  - Emit `writeVarint((Δxor * 2) + 1)`
  - Emit `writeVarint(R)`
- Else ($R < 3$):
  - Emit `writeVarint(Δxor * 2)`

---

## 6. Reference Implementations

- **Go Converter CLI**: [vcd-converter-cli](https://github.com/techarts/vcd-converter-cli)
- **TypeScript / WebAssembly Parser**: Tangram EDA Web Suite
- **Interactive Web Viewer (Live Demo)**: [https://tangram.techarts.cn/wave](https://tangram.techarts.cn/wave)

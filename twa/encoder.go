package twa

import (
	"bytes"
	"encoding/binary"
	"math"
	"sort"

	"github.com/techarts/vcd-converter-cli/vcd"
)

type ByteBuffer struct {
	buf []byte
}

func NewByteBuffer(cap int) *ByteBuffer {
	return &ByteBuffer{buf: make([]byte, 0, cap)}
}

func (b *ByteBuffer) WriteByte(val byte) {
	b.buf = append(b.buf, val)
}

func (b *ByteBuffer) WriteBytes(val []byte) {
	b.buf = append(b.buf, val...)
}

func (b *ByteBuffer) WriteVarint(val uint32) {
	v := val
	for v >= 0x80 {
		b.buf = append(b.buf, byte((v&0x7f)|0x80))
		v >>= 7
	}
	b.buf = append(b.buf, byte(v&0x7f))
}

func (b *ByteBuffer) Bytes() []byte {
	return b.buf
}

func encodeTimesDelta(times []float64) []byte {
	n := len(times)
	if n == 0 {
		return []byte{}
	}
	deltas := make([]uint32, n)
	var lastTime float64 = 0
	for i := 0; i < n; i++ {
		curTime := math.Round(times[i])
		var dt uint32 = 0
		if curTime >= lastTime {
			dt = uint32(curTime - lastTime)
		}
		deltas[i] = dt
		lastTime = curTime
	}

	out := NewByteBuffer(n * 2)
	i := 0
	for i < n {
		dt := deltas[i]
		runLen := 1
		for i+runLen < n && deltas[i+runLen] == dt {
			runLen++
		}
		if runLen >= 3 {
			// Tagged RLE: lower bit 1
			out.WriteVarint((dt * 2) + 1)
			out.WriteVarint(uint32(runLen))
			i += runLen
		} else {
			// Single sample: lower bit 0
			out.WriteVarint(dt * 2)
			i++
		}
	}
	return out.Bytes()
}

func encodeBitValues(values []uint32) []byte {
	n := len(values)
	if n == 0 {
		return []byte{}
	}
	out := NewByteBuffer(n/2 + 16)
	i := 0
	for i < n {
		// 1. Detect alternating 0-1 clock toggles
		startVal := byte(values[i] & 0x03)
		if startVal <= 1 {
			toggleLen := 1
			for i+toggleLen < n && byte(values[i+toggleLen]&0x03) == ((startVal+byte(toggleLen%2))%2) {
				toggleLen++
			}
			if toggleLen >= 6 {
				// Toggle RLE Opcode: 0b10100000 | startVal
				out.WriteByte(0xa0 | startVal)
				out.WriteVarint(uint32(toggleLen))
				i += toggleLen
				continue
			}
		}

		// 2. Detect constant run
		val := byte(values[i] & 0x03)
		runLen := 1
		for i+runLen < n && byte(values[i+runLen]&0x03) == val {
			runLen++
		}

		if runLen >= 4 {
			// RLE Opcode: 0b11000000 | val
			out.WriteByte(0xc0 | val)
			out.WriteVarint(uint32(runLen))
			i += runLen
		} else {
			// Literal packed 4-sample byte
			var byteVal byte = 0
			count := 0
			for count < 4 && i < n {
				if count > 0 && i+3 < n {
					testRun := 1
					tv := byte(values[i] & 0x03)
					for testRun < 4 && byte(values[i+testRun]&0x03) == tv {
						testRun++
					}
					if testRun >= 4 {
						break
					}
				}
				v := byte(values[i] & 0x03)
				byteVal |= (v << (count * 2))
				count++
				i++
			}
			out.WriteByte(byte((count - 1) & 0x03))
			out.WriteByte(byteVal)
		}
	}
	return out.Bytes()
}

func encodeBusValues(values []uint32) []byte {
	n := len(values)
	if n == 0 {
		return []byte{}
	}
	out := NewByteBuffer(n * 2)
	i := 0
	var lastVal uint32 = 0
	for i < n {
		curVal := values[i]
		xorDiff := curVal ^ lastVal

		runLen := 1
		for i+runLen < n && values[i+runLen] == curVal {
			runLen++
		}
		if runLen >= 3 {
			// Tagged RLE: lower bit 1
			out.WriteVarint((xorDiff * 2) + 1)
			out.WriteVarint(uint32(runLen))
			i += runLen
		} else {
			// Single sample: lower bit 0
			out.WriteVarint(xorDiff * 2)
			i++
		}
		lastVal = curVal
	}
	return out.Bytes()
}

type SignalMeta struct {
	SigKey         string
	Width          uint16
	SigType        uint8 // 0: 1-bit, 1: Bus
	NumTransitions uint32
	TimesOffset    uint32
	TimesByteLen   uint32
	ValuesOffset   uint32
	ValuesByteLen  uint32
	PoolOffset     uint32
	PoolByteLen    uint32
}

func EncodeTwv(parsed *vcd.VcdResult) ([]byte, error) {
	var body bytes.Buffer

	// Header buffer (32 bytes)
	headerBuf := make([]byte, 32)
	headerBuf[0] = 0x54                             // 'T'
	headerBuf[1] = 0x54                             // 'T'
	headerBuf[2] = 0x57                             // 'W'
	headerBuf[3] = 0x56                             // 'V'
	binary.LittleEndian.PutUint16(headerBuf[4:], 1) // Version 1
	binary.LittleEndian.PutUint16(headerBuf[6:], 0) // Flags 0

	// Collect and sort signal paths for deterministic output
	signalPaths := make([]string, 0, len(parsed.Signals))
	for path := range parsed.Signals {
		signalPaths = append(signalPaths, path)
	}
	sort.Strings(signalPaths)

	binary.LittleEndian.PutUint16(headerBuf[8:], uint16(len(signalPaths)))
	binary.LittleEndian.PutUint64(headerBuf[16:], math.Float64bits(parsed.MaxTime))

	body.Write(headerBuf)
	currentOffset := uint32(32)

	metaList := make([]*SignalMeta, 0, len(signalPaths))

	for _, sigKey := range signalPaths {
		sig := parsed.Signals[sigKey]
		numTransitions := uint32(len(sig.Times))
		isBus := len(sig.BusValues) > 0 || sig.Width > 1
		sigType := uint8(0)
		if isBus {
			sigType = 1
		}

		width := uint16(sig.Width)
		if width == 0 {
			if isBus {
				width = 8
			} else {
				width = 1
			}
		}

		timesOffset := currentOffset
		timesByteLen := uint32(0)
		if numTransitions > 0 {
			timesPacked := encodeTimesDelta(sig.Times)
			body.Write(timesPacked)
			timesByteLen = uint32(len(timesPacked))
			currentOffset += timesByteLen
		}

		valuesOffset := currentOffset
		valuesByteLen := uint32(0)
		if numTransitions > 0 {
			if isBus {
				busValsPacked := encodeBusValues(sig.Values)
				body.Write(busValsPacked)
				valuesByteLen = uint32(len(busValsPacked))
				currentOffset += valuesByteLen
			} else {
				bitValsPacked := encodeBitValues(sig.Values)
				body.Write(bitValsPacked)
				valuesByteLen = uint32(len(bitValsPacked))
				currentOffset += valuesByteLen
			}
		}

		poolOffset := uint32(0)
		poolByteLen := uint32(0)
		if isBus && len(sig.BusValues) > 0 {
			poolOffset = currentOffset
			poolHead := make([]byte, 4)
			binary.LittleEndian.PutUint32(poolHead, uint32(len(sig.BusValues)))
			body.Write(poolHead)
			poolSize := uint32(4)

			for _, valStr := range sig.BusValues {
				valBytes := []byte(valStr)
				valHead := make([]byte, 2)
				binary.LittleEndian.PutUint16(valHead, uint16(len(valBytes)))
				body.Write(valHead)
				body.Write(valBytes)
				poolSize += 2 + uint32(len(valBytes))
			}
			poolByteLen = poolSize
			currentOffset += poolSize
		}

		metaList = append(metaList, &SignalMeta{
			SigKey:         sigKey,
			Width:          width,
			SigType:        sigType,
			NumTransitions: numTransitions,
			TimesOffset:    timesOffset,
			TimesByteLen:   timesByteLen,
			ValuesOffset:   valuesOffset,
			ValuesByteLen:  valuesByteLen,
			PoolOffset:     poolOffset,
			PoolByteLen:    poolByteLen,
		})
	}

	// Set Directory Offset in header
	directoryOffset := currentOffset
	outBuf := body.Bytes()
	binary.LittleEndian.PutUint32(outBuf[10:], directoryOffset)

	dirBuf := new(bytes.Buffer)
	for _, meta := range metaList {
		pathBytes := []byte(meta.SigKey)
		dirEntry := make([]byte, 33)
		binary.LittleEndian.PutUint16(dirEntry[0:], uint16(len(pathBytes)))
		binary.LittleEndian.PutUint16(dirEntry[2:], meta.Width)
		dirEntry[4] = meta.SigType
		binary.LittleEndian.PutUint32(dirEntry[5:], meta.NumTransitions)
		binary.LittleEndian.PutUint32(dirEntry[9:], meta.TimesOffset)
		binary.LittleEndian.PutUint32(dirEntry[13:], meta.TimesByteLen)
		binary.LittleEndian.PutUint32(dirEntry[17:], meta.ValuesOffset)
		binary.LittleEndian.PutUint32(dirEntry[21:], meta.ValuesByteLen)
		binary.LittleEndian.PutUint32(dirEntry[25:], meta.PoolOffset)
		binary.LittleEndian.PutUint32(dirEntry[29:], meta.PoolByteLen)

		dirBuf.Write(dirEntry)
		dirBuf.Write(pathBytes)
	}

	outBuf = append(outBuf, dirBuf.Bytes()...)
	return outBuf, nil
}

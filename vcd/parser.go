package vcd

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
)

type Signal struct {
	Symbol    string
	Name      string
	Width     int
	Path      string
	Times     []float64
	Values    []uint32
	BusValues []string
	busHashMap map[uint32]uint32
}

type Scope struct {
	Name     string
	Children []*Scope
	Signals  []*Signal
}

type VcdResult struct {
	Signals      map[string]*Signal
	SymbolToPath map[string]string
	Hierarchy    *Scope
	MaxTime      float64
}

type Parser struct {
	InDefinitions         bool
	CurrentTime           float64
	MaxTime               float64
	RootScope             *Scope
	ScopeStack            []*Scope
	Signals               map[string]*Signal
	SymbolToPath          map[string]string
	SymbolToSig           map[string]*Signal
	SingleCharSymbolToSig [128]*Signal
	TwoCharSymbolToSig    [16384]*Signal
	ThreeCharSymbolToSig  [2097152]*Signal
}

func NewParser() *Parser {
	root := &Scope{Name: "Root", Children: []*Scope{}, Signals: []*Signal{}}
	return &Parser{
		InDefinitions: true,
		RootScope:     root,
		ScopeStack:    []*Scope{root},
		Signals:       make(map[string]*Signal),
		SymbolToPath:  make(map[string]string),
		SymbolToSig:   make(map[string]*Signal),
	}
}

func fnv32(b []byte) uint32 {
	var hash uint32 = 2166136261
	for _, c := range b {
		hash = (hash ^ uint32(c)) * 16777619
	}
	return hash
}

func (p *Parser) pushSample(sig *Signal, t float64, valCode uint32) {
	sig.Times = append(sig.Times, t)
	sig.Values = append(sig.Values, valCode)
}

func (p *Parser) getSignalForSymbolBytes(buf []byte) *Signal {
	symLen := len(buf)
	if symLen == 1 {
		b0 := buf[0]
		if b0 < 128 {
			return p.SingleCharSymbolToSig[b0]
		}
	} else if symLen == 2 {
		b0, b1 := buf[0], buf[1]
		if b0 < 128 && b1 < 128 {
			return p.TwoCharSymbolToSig[((uint32(b0)&0x7F)<<7)|(uint32(b1)&0x7F)]
		}
	} else if symLen == 3 {
		b0, b1, b2 := buf[0], buf[1], buf[2]
		if b0 < 128 && b1 < 128 && b2 < 128 {
			return p.ThreeCharSymbolToSig[((uint32(b0)&0x7F)<<14)|((uint32(b1)&0x7F)<<7)|(uint32(b2)&0x7F)]
		}
	}
	return p.SymbolToSig[string(buf)]
}

func (p *Parser) getOrAddBusValueIndex(sig *Signal, valBytes []byte) uint32 {
	hash := fnv32(valBytes)
	if idx, found := sig.busHashMap[hash]; found {
		return idx
	}
	valStr := string(valBytes)
	idx := uint32(len(sig.BusValues))
	sig.BusValues = append(sig.BusValues, valStr)
	if sig.busHashMap == nil {
		sig.busHashMap = make(map[uint32]uint32)
	}
	sig.busHashMap[hash] = idx
	return idx
}

func (p *Parser) ParseFile(filePath string) (*VcdResult, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := bufio.NewReaderSize(f, 1024*1024) // 1MB read buffer

	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			p.parseLineBytes(line)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	hierarchy := p.RootScope
	if len(p.RootScope.Children) == 1 {
		hierarchy = p.RootScope.Children[0]
	}

	return &VcdResult{
		Signals:      p.Signals,
		SymbolToPath: p.SymbolToPath,
		Hierarchy:    hierarchy,
		MaxTime:      p.MaxTime,
	}, nil
}

func (p *Parser) parseLineBytes(line []byte) {
	start := 0
	lineEnd := len(line)
	for start < lineEnd && line[start] <= 32 {
		start++
	}
	for lineEnd > start && line[lineEnd-1] <= 32 {
		lineEnd--
	}
	if start >= lineEnd {
		return
	}

	firstCode := line[start]

	// Timestamp line: '#'
	if firstCode == '#' {
		if p.InDefinitions {
			p.InDefinitions = false
		}
		var t float64 = 0
		for i := start + 1; i < lineEnd; i++ {
			c := line[i]
			if c >= '0' && c <= '9' {
				t = t*10 + float64(c-'0')
			}
		}
		p.CurrentTime = t
		if t > p.MaxTime {
			p.MaxTime = t
		}
		return
	}

	if p.InDefinitions {
		p.parseDefinitionLine(string(line[start:lineEnd]))
		return
	}

	// Directives starting with '$'
	if firstCode == '$' {
		return
	}

	// Bus value change: 'b' or 'B'
	if firstCode == 'b' || firstCode == 'B' {
		spaceIdx := -1
		for i := start + 1; i < lineEnd; i++ {
			if line[i] == ' ' || line[i] == '\t' {
				spaceIdx = i
				break
			}
		}
		if spaceIdx != -1 && spaceIdx < lineEnd {
			symStart := spaceIdx + 1
			for symStart < lineEnd && line[symStart] <= 32 {
				symStart++
			}
			if symStart < lineEnd {
				sig := p.getSignalForSymbolBytes(line[symStart:lineEnd])
				if sig != nil {
					idx := p.getOrAddBusValueIndex(sig, line[start+1:spaceIdx])
					p.pushSample(sig, p.CurrentTime, idx+4)
				}
			}
		}
		return
	}

	// 1-bit or scalar value change: <valCode><symbol>
	symStart := start + 1
	sig := p.getSignalForSymbolBytes(line[symStart:lineEnd])
	if sig != nil {
		var valCode uint32 = 0
		switch firstCode {
		case '0':
			valCode = 0
		case '1':
			valCode = 1
		case 'x', 'X':
			valCode = 2
		case 'z', 'Z':
			valCode = 3
		default:
			idx := p.getOrAddBusValueIndex(sig, line[start:start+1])
			valCode = idx + 4
		}
		p.pushSample(sig, p.CurrentTime, valCode)
	}
}

func (p *Parser) parseDefinitionLine(line string) {
	if strings.HasPrefix(line, "$scope") {
		parts := strings.Fields(line)
		name := "module"
		if len(parts) >= 3 {
			name = parts[2]
		}
		newScope := &Scope{Name: name, Children: []*Scope{}, Signals: []*Signal{}}
		parent := p.ScopeStack[len(p.ScopeStack)-1]
		parent.Children = append(parent.Children, newScope)
		p.ScopeStack = append(p.ScopeStack, newScope)
	} else if strings.HasPrefix(line, "$upscope") {
		if len(p.ScopeStack) > 1 {
			p.ScopeStack = p.ScopeStack[:len(p.ScopeStack)-1]
		}
	} else if strings.HasPrefix(line, "$var") {
		parts := strings.Fields(line)
		if len(parts) < 4 {
			return
		}
		width, _ := strconv.Atoi(parts[2])
		if width <= 0 {
			width = 1
		}
		symbol := parts[3]
		name := "var"
		if len(parts) >= 5 {
			name = parts[4]
			if len(parts) >= 6 && parts[5] != "$end" {
				name += parts[5]
			}
		}

		pathParts := make([]string, 0, len(p.ScopeStack))
		for _, s := range p.ScopeStack[1:] {
			pathParts = append(pathParts, s.Name)
		}
		pathParts = append(pathParts, name)
		path := strings.Join(pathParts, ".")

		sig := &Signal{
			Symbol:     symbol,
			Name:       name,
			Width:      width,
			Path:       path,
			Times:      make([]float64, 0, 1024),
			Values:     make([]uint32, 0, 1024),
			BusValues:  make([]string, 0),
			busHashMap: make(map[uint32]uint32),
		}

		p.Signals[path] = sig
		p.SymbolToPath[symbol] = path
		p.SymbolToSig[symbol] = sig

		symLen := len(symbol)
		if symLen == 1 {
			c0 := symbol[0]
			if c0 < 128 {
				p.SingleCharSymbolToSig[c0] = sig
			}
		} else if symLen == 2 {
			c0, c1 := symbol[0], symbol[1]
			if c0 < 128 && c1 < 128 {
				p.TwoCharSymbolToSig[((uint32(c0)&0x7F)<<7)|(uint32(c1)&0x7F)] = sig
			}
		} else if symLen == 3 {
			c0, c1, c2 := symbol[0], symbol[1], symbol[2]
			if c0 < 128 && c1 < 128 && c2 < 128 {
				p.ThreeCharSymbolToSig[((uint32(c0)&0x7F)<<14)|((uint32(c1)&0x7F)<<7)|(uint32(c2)&0x7F)] = sig
			}
		}

		currentScope := p.ScopeStack[len(p.ScopeStack)-1]
		currentScope.Signals = append(currentScope.Signals, sig)
	} else if strings.HasPrefix(line, "$enddefinitions") {
		p.InDefinitions = false
	}
}

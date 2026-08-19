package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/techarts/vcd-converter-cli/twa"
	"github.com/techarts/vcd-converter-cli/vcd"
)

const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

func formatFileSize(bytes int64) string {
	const unit = 1024.0
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func main() {
	outFlag := flag.String("o", "", "Output TWV file path (default: <input>.twv)")
	flag.StringVar(outFlag, "out", "", "Output TWV file path (default: <input>.twv)")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println(colorBold + "Tangram TWV Waveform Converter v1.0" + colorReset)
		fmt.Println(colorDim + "High-speed CLI tool for converting VCD trace files to compact TWV v1 (.twv) format." + colorReset)
		fmt.Println("\nUsage:")
		fmt.Println("  vcd-converter [options] <input.vcd>")
		fmt.Println("\nOptions:")
		fmt.Println("  -o, --out <file.twv>   Specify custom output file path")
		os.Exit(1)
	}

	inputPath := args[0]
	inputFileInfo, err := os.Stat(inputPath)
	if err != nil {
		fmt.Printf("%s[Error]%s Failed to read input file: %v\n", "\033[31m", colorReset, err)
		os.Exit(1)
	}

	outputPath := *outFlag
	if outputPath == "" {
		ext := filepath.Ext(inputPath)
		if strings.EqualFold(ext, ".vcd") {
			outputPath = inputPath[:len(inputPath)-len(ext)] + ".twv"
		} else {
			outputPath = inputPath + ".twv"
		}
	}

	startTime := time.Now()

	fmt.Println()
	fmt.Printf("%s%s  Tangram TWA Waveform Converter v3.0%s\n\n", colorBold, colorCyan, colorReset)

	// Step 1: Parse VCD File
	parser := vcd.NewParser()
	parsedResult, err := parser.ParseFile(inputPath)
	if err != nil {
		fmt.Printf("%s[Error]%s VCD Parsing failed: %v\n", "\033[31m", colorReset, err)
		os.Exit(1)
	}

	totalTransitions := 0
	for _, sig := range parsedResult.Signals {
		totalTransitions += len(sig.Times)
	}

	fmt.Printf("  %s✔%s  Parsed VCD metadata (%s%d signals%s, %s%s value changes%s)\n",
		colorGreen, colorReset, colorBold, len(parsedResult.Signals), colorReset, colorBold, fmt.Sprintf("%d", totalTransitions), colorReset)

	// Step 2: Encode into TWA v3 Format
	twvBytes, err := twa.EncodeTwv(parsedResult)
	if err != nil {
		fmt.Printf("%s[Error]%s TWA Encoding failed: %v\n", "\033[31m", colorReset, err)
		os.Exit(1)
	}

	fmt.Printf("  %s✔%s  Compressed & Encrypted binary stream into TWA format\n\n", colorGreen, colorReset)

	// Step 3: Write Output File
	err = os.WriteFile(outputPath, twvBytes, 0644)
	if err != nil {
		fmt.Printf("%s[Error]%s Failed to write output file: %v\n", "\033[31m", colorReset, err)
		os.Exit(1)
	}

	elapsed := time.Since(startTime)

	inputSize := inputFileInfo.Size()
	outputSize := int64(len(twvBytes))
	compressionRatio := 0.0
	if inputSize > 0 {
		compressionRatio = (1.0 - float64(outputSize)/float64(inputSize)) * 100.0
	}

	fmt.Printf("  %sInput:  %s%s  (%s)\n", colorDim, colorReset, filepath.Base(inputPath), formatFileSize(inputSize))
	fmt.Printf("  %sOutput: %s%s%s  (%s)  [%sCompression: %.1f%%%s]\n",
		colorDim, colorGreen, filepath.Base(outputPath), colorReset, formatFileSize(outputSize), colorYellow, compressionRatio, colorReset)
	fmt.Printf("  %sTime:   %s%.2fs%s\n\n", colorDim, colorBold, elapsed.Seconds(), colorReset)

	fmt.Println("  --------------------------------------------------")
	fmt.Println("  To inspect waveform traces:")
	fmt.Printf("    %sOpen:%s %shttp://tangram.techarts.cn/wave%s\n", colorDim, colorReset, colorCyan, colorReset)
	fmt.Printf("    %sDrop:%s %s%s%s into the viewer for sub-second rendering.\n\n", colorDim, colorReset, colorBold, filepath.Base(outputPath), colorReset)
}

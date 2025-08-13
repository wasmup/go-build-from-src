package main

import (
	"log/slog"
	"runtime"
	"time"

	"github.com/klauspost/cpuid/v2"
)

func main() {
	slog.Info(`Go`, `Version`, runtime.Version(), `OS`, runtime.GOOS, `ARCH`, runtime.GOARCH, `GOAMD64`, AMD64Level(), `now`, time.Now(), `Local`, time.Local)
}

func AMD64Level() string {
	level := `v1`
	if cpuid.CPU.Supports(cpuid.SSE3, cpuid.SSSE3, cpuid.SSE4, cpuid.SSE42, cpuid.POPCNT, cpuid.LAHF) {
		level = `v2`
	}
	if cpuid.CPU.Supports(cpuid.AVX, cpuid.AVX2, cpuid.BMI1, cpuid.BMI2, cpuid.FMA3, cpuid.LZCNT, cpuid.MOVBE, cpuid.F16C) {
		level = `v3`
	}
	if cpuid.CPU.Supports(cpuid.AVX512F, cpuid.AVX512BW, cpuid.AVX512CD, cpuid.AVX512DQ, cpuid.AVX512VL) {
		level = `v4`
	}
	return level
}

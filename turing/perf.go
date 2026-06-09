package turing

import (
	"fmt"
	"time"
)

type PerformanceConfig struct {
	timeout time.Duration
}

type PerformanceResult struct {
	numCycles uint64
}

func NewPerformanceConfig() *PerformanceConfig {
	return new(PerformanceConfig)
}

func (p *PerformanceConfig) WithTimeout(timeout time.Duration) *PerformanceConfig {
	p.timeout = timeout
	return p
}

func NewPerformanceResult() *PerformanceResult {
	return new(PerformanceResult)
}

func (p *PerformanceResult) WithNumClockCycles(numCycles uint64) *PerformanceResult {
	p.numCycles = numCycles
	return p
}

func (p *PerformanceResult) String() string {
	return fmt.Sprintf("Number of clock cycles: %d", p.numCycles)
}

func RunPerformanceTest[IF, OF, F CellValue](tm *TuringMachine[IF, OF, F], p *PerformanceConfig) *PerformanceResult {

	var terminated, illegalState, timeout bool
	var numCycles uint64 = 0
	ticker := time.NewTicker(p.timeout)
	defer ticker.Stop()
	for {
		select {
		default:
			_, terminated, illegalState = tm.ClockCycle()
			numCycles++
		case <-ticker.C:
			timeout = true
		}
		if timeout || terminated || illegalState {
			break
		}
		if numCycles >= 18446744073709551614 {
			panic("Reached uint64 max")
		}
	}
	return NewPerformanceResult().WithNumClockCycles(numCycles)
}

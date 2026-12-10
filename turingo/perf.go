/**
 * Copyright (C) 2026 Abzicht (https://github.com/abzicht)
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
package turingo

import (
	"fmt"
	"time"

	"github.com/abzicht/llog"
)

type PerformanceConfig struct {
	timeout  time.Duration
	maxSteps int64
}

type PerformanceResult struct {
	duration time.Duration
	numSteps uint64
}

func NewPerformanceConfig() *PerformanceConfig {
	return new(PerformanceConfig)
}

func (p *PerformanceConfig) WithTimeout(timeout time.Duration) *PerformanceConfig {
	p.timeout = timeout
	return p
}

func (p *PerformanceConfig) WithMaxSteps(maxSteps int64) *PerformanceConfig {
	p.maxSteps = maxSteps
	return p
}

func NewPerformanceResult() *PerformanceResult {
	return new(PerformanceResult)
}

func (p *PerformanceResult) WithDuration(duration time.Duration) *PerformanceResult {
	p.duration = duration
	return p
}

func (p *PerformanceResult) WithNumSteps(numSteps uint64) *PerformanceResult {
	p.numSteps = numSteps
	return p
}

func (p *PerformanceResult) String() string {
	return fmt.Sprintf("Number of steps: %d; Duration: %s", p.numSteps, p.duration)
}

func RunPerformanceTest[F CellValue](tm *TuringMachine[F], p *PerformanceConfig) *PerformanceResult {

	var terminated, illegalState, timeout bool
	var numSteps uint64 = 0
	var ticker *time.Ticker
	time_at_start := time.Now()
	if p.timeout > 0 {
		ticker = time.NewTicker(p.timeout)
		defer ticker.Stop()
	}
	for {
		_, _, terminated, illegalState = tm.ClockCycle()
		numSteps++
		if p.timeout > 0 {
			select {
			default:
			case <-ticker.C:
				timeout = true
			}
		}
		if timeout || terminated || illegalState {
			break
		}
		if p.maxSteps > 0 && numSteps >= uint64(p.maxSteps) {
			break
		}
		if numSteps >= 18446744073709551615 {
			llog.Panic("Step counter reached uint64 max")
		}
	}
	return NewPerformanceResult().WithDuration(time.Since(time_at_start)).WithNumSteps(numSteps)
}

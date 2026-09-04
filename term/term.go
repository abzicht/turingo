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

package term

import (
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/abzicht/turingo/turing"
	"github.com/gdamore/tcell/v2"
)

type TermState[IF, OF, F turing.CellValue] struct {
	screen         tcell.Screen
	stepInterval   time.Duration
	tm             *turing.TuringMachine[IF, OF, F]
	style          tcell.Style
	styleHighlight tcell.Style
	styleEmpty     tcell.Style
	cellSize       int
	offsetKey      int
	offsetValue    int
	footer         string
	isManual       bool
	terminated     bool
	illegalState   bool
}

func NewTermState[IF, OF, F turing.CellValue](screen tcell.Screen, stepInterval time.Duration, tm *turing.TuringMachine[IF, OF, F], cellSize int) *TermState[IF, OF, F] {
	t := new(TermState[IF, OF, F])
	t.screen = screen
	t.stepInterval = stepInterval
	t.tm = tm
	t.cellSize = cellSize
	t.style = tcell.StyleDefault.Foreground(tcell.ColorWhite)
	t.styleHighlight = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)
	t.styleEmpty = tcell.StyleDefault.Foreground(tcell.ColorGray)
	t.offsetKey = 0
	t.offsetValue = 22
	t.isManual = true
	return t
}

// Render string
func drawText(s tcell.Screen, x, y int, style *tcell.Style, text string) {
	for i, r := range text {
		s.SetContent(x+i, y, r, nil, *style)
	}
}

type textStyled struct {
	text  string
	style *tcell.Style
}

func drawTexts(s tcell.Screen, x, y int, texts ...textStyled) {
	offset := 0
	for _, ts := range texts {
		drawText(s, x+offset, y, ts.style, ts.text)
		offset += len(ts.text)
	}
}

// Render tape. Of each cell, a maximum of cellSize characters are printed
func drawTape[F turing.CellValue](s tcell.Screen, x, y int, tape *turing.Tape[F], style, headStyle, emptyStyle *tcell.Style, tapeOffset, tapeLen turing.CellIndex, cellSize int) {
	cellWidth := cellSize + 1 /* 3 = len("[] ") */
	// tapeLen = number of visible cells
	for i := tapeOffset; i < tapeOffset+tapeLen; i++ {
		cell := tape.ReadAt(i)
		value := tape.ReadAt(i).String()
		if len(value) > cellSize {
			value = value[:cellSize-1] + "…"
		}
		// Draw cell like [x]
		s.SetContent(x+int(i-tapeOffset)*(cellWidth)+0, y, ' ', nil, *style)
		if i == tape.Head() {
			s.PutStrStyled(x+int(i-tapeOffset)*(cellWidth)+1, y, value, *headStyle)
		} else if cell.IsEmpty() {
			s.PutStrStyled(x+int(i-tapeOffset)*(cellWidth)+1, y, value, *emptyStyle)
		} else {
			s.PutStrStyled(x+int(i-tapeOffset)*(cellWidth)+1, y, value, *style)
		}
		//s.SetContent(x+int(i-tapeOffset)*(cellWidth)+1+len(ch), y, ':', nil, *style)
	}
	// draw head arrow on next line if head within width
	if tape.Head() >= tapeOffset && tape.Head() < tapeOffset+tapeLen {
		arrowX := x + int(tape.Head()-tapeOffset)*(cellWidth) + 1
		s.SetContent(arrowX, y+1, '🡱', nil, *headStyle)
	}
}

// Call before rendering a new screen
func (t *TermState[IF, OF, F]) prepareScreen() {
	t.screen.Clear()
}

// Render entire screen
func (t *TermState[IF, OF, F]) renderScreen() {
	/* 1: Title
	 * 2:
	 * 3: State: ####
	 * 4:
	 * 5: Input: []
	 * 8: Working: []
	 * ...
	 * x: Output: []
	 */
	w, _ := t.screen.Size()

	termLine := 0
	{
		// Title
		styleManual := &t.style
		styleAutomatic := &t.style
		if t.isManual {
			styleManual = &t.styleHighlight
		} else {
			styleAutomatic = &t.styleHighlight
		}
		drawTexts(t.screen, t.offsetKey, termLine,
			textStyled{text: "Turing Machine Viewer (Space=", style: &t.style},
			textStyled{text: "manual", style: styleManual},
			textStyled{text: ", A=", style: &t.style},
			textStyled{text: "automatic", style: styleAutomatic},
			textStyled{text: ", +/-=increase/decrease speed, :{string}<ENTER>=Write string to input tape, Esc/Q/Ctrl-C=quit)", style: &t.style},
		)
	}
	termLine += 2
	{
		drawText(t.screen, t.offsetKey, termLine, &t.style, "Clock:")
		freq_hz := float64(1*time.Second) / float64(t.stepInterval/time.Nanosecond)
		interval_ns := t.stepInterval / time.Nanosecond
		drawText(t.screen, t.offsetValue, termLine, &t.style, fmt.Sprintf("%.1fHz (interval: %dns)", freq_hz, interval_ns))
		termLine += 1
	}

	// States line
	drawText(t.screen, t.offsetKey, termLine, &t.style, "State: ")
	if t.tm.GetState().IsTerminating() {
		drawText(t.screen, t.offsetValue, termLine, &t.style, string(t.tm.GetState().ID())+" (terminating)")
	} else if t.illegalState {
		drawText(t.screen, t.offsetValue, termLine, &t.style, string(t.tm.GetState().ID())+" (wrong input / illegal state)")
	} else {
		drawText(t.screen, t.offsetValue, termLine, &t.style, string(t.tm.GetState().ID()))
	}
	termLine += 3

	// Determine tape width based on terminal width
	cellWidth := t.cellSize + 1 // "x "
	maxCells := turing.CellIndex((w - 20) / cellWidth)
	if maxCells < 8 {
		maxCells = 8
	}
	if maxCells > 80 {
		maxCells = 80
	}
	// Input tape
	drawText(t.screen, t.offsetKey, termLine, &t.style, fmt.Sprintf("Input [%s]:  ", t.tm.Input.Min().String()))
	drawTape(t.screen, t.offsetValue, termLine, t.tm.Input, &t.style, &t.styleHighlight, &t.styleEmpty, t.tm.Input.Min()-maxCells/2, maxCells, t.cellSize)
	termLine += 3
	// Working tape
	for i, _ := range t.tm.Working {
		drawText(t.screen, t.offsetKey, termLine, &t.style, fmt.Sprintf("Working #%d [%s]:", 1+i, t.tm.Working[i].Min().String()))
		drawTape(t.screen, t.offsetValue, termLine, t.tm.Working[i], &t.style, &t.styleHighlight, &t.styleEmpty, t.tm.Working[i].Min()-maxCells/2, maxCells, t.cellSize)
		termLine += 1
	}
	termLine += 2

	// Output tape
	drawText(t.screen, t.offsetKey, termLine, &t.style, fmt.Sprintf("Output [%s]: ", (t.tm.Output.Min()).String()))
	drawTape(t.screen, t.offsetValue, termLine, t.tm.Output, &t.style, &t.styleHighlight, &t.styleEmpty, t.tm.Output.Min(), maxCells, t.cellSize)
	termLine += 3

	// Footer
	drawText(t.screen, t.offsetKey, termLine, &t.style, t.footer)

	t.screen.Show()
}

// Create a new terminal-bound Turing Machine simulation.
// cellSize: maximum number of characters per tape cell printed to terminal
func TermRunTuringMachine[IF, OF, F turing.CellValue](tm *turing.TuringMachine[IF, OF, F], cellSize int, parseInputF turing.ValParserFn[IF]) {
	// Init tcell screen
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(fmt.Sprintf("Failed to create screen: %v", err))
	}
	if err := screen.Init(); err != nil {
		panic(fmt.Sprintf("Failed to init screen: %v", err))
	}
	defer screen.Fini()
	termState := NewTermState[IF, OF, F](screen, 200*time.Millisecond, tm, cellSize)

	tm.WithStateLogger(NewTermStateLogger[IF, OF, F](termState))

	// Handle Ctrl-C to ensure tcell cleans up
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() {
		<-sig
		screen.Fini()
		os.Exit(0)
	}()

	// Initial render
	termState.prepareScreen()
	//termState.renderScreen()

	// Event loop
	evtCh := make(chan tcell.Event, 10)
	go func() {
		for {
			evtCh <- screen.PollEvent()
		}
	}()

	ticker := time.NewTicker(termState.stepInterval)
	defer ticker.Stop()

	termState.terminated = false
	termState.illegalState = false
	stdinStateIsCmd := true
	var stdinString string
	for {
		if termState.terminated || termState.illegalState {
			// In case of program stop, switch to manual
			termState.isManual = true
		}
		select {
		case ev := <-evtCh:
			switch tev := ev.(type) {
			case *tcell.EventKey:
				switch tev.Key() {
				case tcell.KeyEsc:
					screen.Fini()
					return
				case tcell.KeyCtrlC:
					screen.Fini()
					return
				case tcell.KeyEnter:
					if !stdinStateIsCmd {
						termState.footer = ""
						tm.WriteInput(parseInputF(stdinString))
						stdinStateIsCmd = true
						termState.prepareScreen()
						termState.renderScreen()
					}
				case tcell.KeyRune:
					r_ev := tev.Rune()
					if !stdinStateIsCmd {
						termState.footer += string(r_ev)
						stdinString += string(r_ev)
						termState.prepareScreen()
						termState.renderScreen()
					} else {
						switch r_ev {
						case '+':
							termState.stepInterval = time.Duration(float64(termState.stepInterval) / 1.1)
							if 1 > termState.stepInterval {
								termState.stepInterval = 1
							}
							ticker.Reset(termState.stepInterval)
							termState.prepareScreen()
							termState.renderScreen()
						case '-':
							termState.stepInterval = time.Duration(float64(termState.stepInterval) * 1.1)
							if 10 > termState.stepInterval {
								termState.stepInterval = 10
							}
							ticker.Reset(termState.stepInterval)
							termState.prepareScreen()
							termState.renderScreen()
						case 'a', 'A':
							termState.isManual = false
						case 'q', 'Q':
							screen.Fini()
							return
						case ' ':
							termState.prepareScreen()
							if !termState.isManual {
								// First ' ' causes switch to manual
								termState.isManual = true
							} else {
								// All ' ' thereafter step a single cycle
								_, termState.terminated, termState.illegalState = tm.ClockCycle()
							}
							termState.renderScreen()
						case ':':
							stdinString = ""
							termState.footer += ": "
							stdinStateIsCmd = false
							termState.prepareScreen()
							termState.renderScreen()
						}
					}
				}
			case *tcell.EventResize:
				screen.Sync()
				termState.prepareScreen()
				termState.renderScreen()
			}
		case <-ticker.C:
			if !termState.isManual {
				// auto-step if not halted
				termState.prepareScreen()
				_, termState.terminated, termState.illegalState = tm.ClockCycle()
				termState.renderScreen()
			}
		}
	}
}

// FileStateLogger is a StateLogger that logs state transitions to a given file
type TermStateLogger[IF, OF, F turing.CellValue] struct {
	termState *TermState[IF, OF, F]
}

func NewTermStateLogger[IF, OF, F turing.CellValue](termState *TermState[IF, OF, F]) *TermStateLogger[IF, OF, F] {
	t := new(TermStateLogger[IF, OF, F])
	t.termState = termState
	return t
}

func (t *TermStateLogger[IF, OF, F]) LogStateChange(currentState *turing.TuringState[IF, OF, F], transition *turing.TuringStateTransition[IF, OF, F]) {
	str := fmt.Sprintf("%s %s\n", currentState.ID(), transition.String())

	drawText(t.termState.screen, t.termState.offsetKey, 4, &t.termState.style, "Transition:")
	drawText(t.termState.screen, t.termState.offsetValue, 4, &t.termState.style, str)
}

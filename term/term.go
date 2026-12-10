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
	"maps"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/abzicht/turingo/turingo"
	"github.com/abzicht/turingo/turingo_plugins"
	"github.com/gdamore/tcell/v2"
)

const (
	SYM_TERM_CMD_BREAK   = "break"
	SYM_TERM_CMD_UNBREAK = "unbreak"
	SYM_TERM_CMD_TAPE    = "tape"
	SYM_TERM_CMD_INPUT   = "in"
	SYM_TERM_CMD_HELP    = "help"
	TERM_HELP_MSG        = `Use ":" with the following commands:
:break [{state}] [{tape}:{value}] Register breakpoint for the given Turing state and / or tape values. Returns ID of newly registered breakpoint
:unbreak {id}            Remove breakpoint with the given ID
:in {value}...           Append one or multiple values to the "in" tape without moving its head
:tape {name}             Report the current cell value of the tape with the given name
:tape {name} {value}     Write the value to the current cell of the tape with the given name`
)

type TermState[F turingo.CellValue] struct {
	screen          tcell.Screen
	stepInterval    time.Duration
	tm              *turingo.TuringMachine[F]
	parseInputF     turingo.ValParserFn[F]
	style           tcell.Style
	styleHighlight  tcell.Style
	styleEmpty      tcell.Style
	cellSize        int
	offsetKey       int // X-offset that keys are drawn at
	offsetValue     int // X-offset that values are drawn at
	tapeXOffset     int // X-offset that tape contents are drawn at
	footer          string
	isManual        bool
	terminated      bool
	illegalState    bool
	maxBreakpointId turingo_plugins.TuringoBreakpointID
	breakpoints     map[turingo_plugins.TuringoBreakpointID]*turingo_plugins.TuringoBreakpoint[F]
	tapeListOffset  int               // offset that the tape list starts at. For scrolling through tapes
	tapeOffset      turingo.CellIndex // global offset in all tapes, for manually scroling through their cells.
}

func NewTermState[F turingo.CellValue](screen tcell.Screen, stepInterval time.Duration, tm *turingo.TuringMachine[F], cellSize int, parseInputF turingo.ValParserFn[F]) *TermState[F] {
	t := new(TermState[F])
	t.screen = screen
	t.stepInterval = stepInterval
	t.tm = tm
	t.cellSize = cellSize
	t.parseInputF = parseInputF
	t.style = tcell.StyleDefault.Foreground(tcell.ColorWhite)
	t.styleHighlight = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)
	t.styleEmpty = tcell.StyleDefault.Foreground(tcell.ColorGray)
	t.offsetKey = 0
	t.offsetValue = 12
	t.tapeXOffset = 0
	t.isManual = true
	t.breakpoints = make(map[turingo_plugins.TuringoBreakpointID]*turingo_plugins.TuringoBreakpoint[F], 0)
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
func drawTape[F turingo.CellValue](s tcell.Screen, x, y int, tape *turingo.Tape[F], style, headStyle, emptyStyle *tcell.Style, tapeOffset, tapeLen turingo.CellIndex, cellSize int) {
	cellWidth := cellSize + 1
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
	// if tape.Head() >= tapeOffset && tape.Head() < tapeOffset+tapeLen {
	// 	arrowX := x + int(tape.Head()-tapeOffset)*(cellWidth) + 1
	// 	s.SetContent(arrowX, y+1, '🡱', nil, *headStyle)
	// }
}

// Call before rendering a new screen
func (t *TermState[F]) prepareScreen() {
	t.screen.Clear()
}

// Render entire screen
func (t *TermState[F]) renderScreen() {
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
			textStyled{text: "step", style: styleManual},
			textStyled{text: ", C=", style: &t.style},
			textStyled{text: "continue", style: styleAutomatic},
			textStyled{text: ", +/-=increase/decrease speed, J/K=scroll down/up, H/L=move left/right, U/I=larger/smaller cell size, :{command}<ENTER>=Run command (see :help), Esc/Q/Ctrl-C=quit)", style: &t.style},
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
	maxCells := turingo.CellIndex((w - 20) / cellWidth)
	if maxCells < 8 {
		maxCells = 8
	}
	if maxCells > 80 {
		maxCells = 80
	}
	// All tapes
	tapeIDs := slices.Collect(maps.Keys(t.tm.GetTapes()))
	slices.Sort(tapeIDs)
	// Here, we know the number of tapes. A good place to fix out-of-bound
	// offset values before using them.
	if 0 > t.tapeListOffset {
		t.tapeListOffset = 0
	} else if len(tapeIDs) < t.tapeListOffset {
		t.tapeListOffset = len(tapeIDs)
	}
	tapeIDs = tapeIDs[t.tapeListOffset:]
	for _, tapeID := range tapeIDs {
		tape := t.tm.GetTape(tapeID)
		tapeOffset := t.tapeOffset + (tape.Head() - maxCells/2) // - tape.Head()%5
		name := fmt.Sprintf("%s (%s):", tapeID, tape.Head().String())
		if len(name) > t.tapeXOffset {
			t.tapeXOffset = len(name) + 1
		}
		drawText(t.screen, t.offsetKey, termLine, &t.style, name)
		drawTape(t.screen, t.tapeXOffset, termLine, tape, &t.style, &t.styleHighlight, &t.styleEmpty, tapeOffset, maxCells, t.cellSize)
		termLine += 1
	}
	termLine += 2

	// Footer
	for line := range strings.Lines(t.footer) {
		drawText(t.screen, t.offsetKey, termLine, &t.style, line)
		termLine += 1
	}

	t.screen.Show()
}

// Parse a breakpoint instruction
func (t *TermState[F]) registerBreakpoint(conditions string) {
	t.maxBreakpointId++
	breakpoint := turingo_plugins.NewTuringoBreakpoint[F](t.maxBreakpointId)
	{
		fields := strings.Fields(conditions)
		if len(fields) < 1 {
			t.footer = fmt.Sprintf("Cannot register breakpoint: no conditions provided.")
			return
		}
		if !strings.Contains(fields[0], turingo.SYM_INSTRUCTION_TAPE_SEP) {
			breakpoint.WithState(turingo.TuringStateID(fields[0]))
			fields = fields[1:]
		}
		tapeValues := make(map[turingo.TapeID]*turingo.CellTransition[F], len(fields))
		for _, val := range fields {
			tapeToks := strings.Split(val, turingo.SYM_INSTRUCTION_TAPE_SEP)
			if len(tapeToks) != 2 {
				t.footer = fmt.Sprintf("Cannot register breakpoint: tape condition (\"%s\") must contain exactly two fields separated by ':'.", val)
				return
			}
			tapeValues[turingo.TapeID(tapeToks[0])] = turingo.CellTransitionParse[F](tapeToks[1], t.parseInputF)
		}
		if len(tapeValues) > 0 {
			precondition := turingo.NewTransitionPrecondition[F](tapeValues)
			breakpoint.WithPrecondition(precondition)
		}
	}
	t.breakpoints[t.maxBreakpointId] = breakpoint
	t.footer = fmt.Sprintf("Registered breakpoint %s", breakpoint)
}

// Remove a potentially registered breakpoint of the given ID
func (t *TermState[F]) removeBreakpoint(id_str string) {
	var id turingo_plugins.TuringoBreakpointID
	id_uint64, err := strconv.ParseUint(id_str, 10, 64)
	id = turingo_plugins.TuringoBreakpointID(id_uint64)
	if err != nil {
		t.footer = fmt.Sprintf("Invalid Breakpoint ID \"%s\": %s", id_str, err)
		return
	}
	breakpoint, ok := t.breakpoints[id]
	if !ok {
		t.footer = fmt.Sprintf("Breakpoint %s not found.", id)
		return
	}
	delete(t.breakpoints, id)
	t.footer = fmt.Sprintf("Removed breakpoint %s.", breakpoint)
}

// Handle commands (passed via ":")
func (t *TermState[F]) handleCommand(cmd string) {
	fields := strings.Fields(cmd)
	if suffix, found := strings.CutPrefix(cmd, SYM_TERM_CMD_BREAK); found {
		t.registerBreakpoint(suffix)
	} else if fields[0] == SYM_TERM_CMD_UNBREAK {
		t.removeBreakpoint(fields[1])
	} else if fields[0] == SYM_TERM_CMD_INPUT {
		for _, value := range fields[1:] {
			t.tm.WriteInput(t.parseInputF(value))
		}
	} else if fields[0] == SYM_TERM_CMD_TAPE {
		if len(fields) < 2 {
			t.footer = fmt.Sprint("Tape command is missing tape name.")
		}
		tape := t.tm.GetTape(turingo.TapeID(fields[1]))
		if len(fields) >= 3 {
			// Value is provided -> write it
			tape.WriteValue(t.parseInputF(fields[2]))
		} else {
			// No value is provided -> report current value
			t.footer = fmt.Sprintf("Tape %s: %s", fields[1], tape.Read().String())
		}
	} else if strings.HasPrefix(fields[0], SYM_TERM_CMD_HELP) {
		t.footer = fmt.Sprint(TERM_HELP_MSG)
	} else {
		t.footer = fmt.Sprintf("Unknown command: %s.", cmd)
	}
}

// Look for breakpoints that match the given (tape) states and perform a break,
// if a match is found.
func (t *TermState[F]) handleBreakpoints(stateID turingo.TuringStateID, tm turingo.TapeManager[F]) {
	for breakpoint := range maps.Values(t.breakpoints) {
		if breakpoint.Match(stateID, tm) {
			t.footer = fmt.Sprintf("Hit breakpoint %s in state %s.", breakpoint.ID, stateID)
			t.isManual = true
		}
	}
}

// Create a new terminal-bound Turing Machine simulation.
// cellSize: maximum number of characters per tape cell printed to terminal
func TermRunTuringMachine[F turingo.CellValue](tm *turingo.TuringMachine[F], cellSize int, parseInputF turingo.ValParserFn[F]) {
	// Init tcell screen
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(fmt.Sprintf("Failed to create screen: %v", err))
	}
	if err := screen.Init(); err != nil {
		panic(fmt.Sprintf("Failed to init screen: %v", err))
	}
	defer screen.Fini()
	termState := NewTermState[F](screen, 200*time.Millisecond, tm, cellSize, parseInputF)

	tm.WithStateLogger(NewTermStateLogger[F](termState))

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
		if stdinStateIsCmd {
			termState.footer = ""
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
						termState.handleCommand(stdinString)
						stdinStateIsCmd = true
						termState.prepareScreen()
						termState.renderScreen()
					}
				case tcell.KeyBackspace:
					if !stdinStateIsCmd {
						// Remove last character in command buffer
						termState.footer = termState.footer[:len(termState.footer)-1]
						stdinString = stdinString[:len(stdinString)-1]
						termState.prepareScreen()
						termState.renderScreen()
					}
				case tcell.KeyRune:
					r_ev := tev.Rune()
					if !stdinStateIsCmd {
						// Append character to command buffer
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
						case 'j', 'J':
							termState.tapeListOffset++
							termState.prepareScreen()
							termState.renderScreen()
						case 'k', 'K':
							termState.tapeListOffset--
							termState.prepareScreen()
							termState.renderScreen()
						case 'h', 'H':
							termState.tapeOffset++
							termState.prepareScreen()
							termState.renderScreen()
						case 'l', 'L':
							termState.tapeOffset--
							termState.prepareScreen()
							termState.renderScreen()
						case 'u', 'U':
							termState.cellSize++
							termState.prepareScreen()
							termState.renderScreen()
						case 'i', 'I':
							termState.cellSize--
							if 1 > termState.cellSize {
								termState.cellSize = 1
							}
							termState.prepareScreen()
							termState.renderScreen()
						case 'c', 'C':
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
								_, _, termState.terminated, termState.illegalState = tm.ClockCycle()
							}
							termState.renderScreen()
						case ':':
							stdinString = ""
							termState.footer += ":"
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
				var currentState *turingo.TuringState[F]
				currentState, _, termState.terminated, termState.illegalState = tm.ClockCycle()
				if nil != currentState {
					termState.handleBreakpoints(currentState.ID(), tm)
				} else if termState.terminated || termState.illegalState {
					termState.isManual = true
				}
				termState.renderScreen()
			}
		}
	}
}

// FileStateLogger is a StateLogger that logs state transitions to the terminal
type TermStateLogger[F turingo.CellValue] struct {
	termState *TermState[F]
}

func NewTermStateLogger[F turingo.CellValue](termState *TermState[F]) *TermStateLogger[F] {
	t := new(TermStateLogger[F])
	t.termState = termState
	return t
}

func (t *TermStateLogger[F]) LogStateChange(currentState *turingo.TuringState[F], transition *turingo.TuringStateTransition[F]) {
	str := fmt.Sprintf("%s %s\n", currentState.ID(), transition.String())

	drawText(t.termState.screen, t.termState.offsetKey, 4, &t.termState.style, "Transition:")
	drawText(t.termState.screen, t.termState.offsetValue, 4, &t.termState.style, str)
}

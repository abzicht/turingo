// Author: Abzicht (https://github.com/abzicht)

package term

import (
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/abzicht/goturing/turing"
	"github.com/gdamore/tcell/v2"
)

type TermState[IF, OF, F turing.CellValue] struct {
	screen       tcell.Screen
	stepInterval time.Duration
	tm           *turing.TuringMachine[IF, OF, F]
	style        tcell.Style
	highlight    tcell.Style
	cellSize     int
	offsetKey    int
	offsetValue  int
	footer       string
}

func NewTermState[IF, OF, F turing.CellValue](screen tcell.Screen, stepInterval time.Duration, tm *turing.TuringMachine[IF, OF, F], cellSize int) *TermState[IF, OF, F] {
	t := new(TermState[IF, OF, F])
	t.screen = screen
	t.stepInterval = stepInterval
	t.tm = tm
	t.cellSize = cellSize
	t.style = tcell.StyleDefault.Foreground(tcell.ColorWhite)
	t.highlight = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)
	t.offsetKey = 0
	t.offsetValue = 22
	return t
}

// Render string
func drawText(s tcell.Screen, x, y int, style *tcell.Style, text string) {
	for i, r := range text {
		s.SetContent(x+i, y, r, nil, *style)
	}
}

// Render tape. Of each cell, a maximum of cellSize characters are printed
func drawTape[F turing.CellValue](s tcell.Screen, x, y int, tape *turing.Tape[F], style, headStyle *tcell.Style, tapeOffset, tapeLen turing.CellIndex, cellSize int) {
	// tapeLen = number of visible cells
	for i := tapeOffset; i < tapeOffset+tapeLen; i++ {
		ch := tape.ReadAt(i).String()
		if len(ch) > cellSize {
			ch = ch[:cellSize-1] + "…"
		}
		// Draw cell like [x]
		s.SetContent(x+int(i-tapeOffset)*(cellSize+3 /* 3 = len("[] ") */)+0, y, '[', nil, *style)
		if i == tape.Head() {
			s.PutStrStyled(x+int(i-tapeOffset)*(cellSize+3)+1, y, ch, *headStyle)
		} else {
			s.PutStrStyled(x+int(i-tapeOffset)*(cellSize+3)+1, y, ch, *style)
		}
		s.SetContent(x+int(i-tapeOffset)*(cellSize+3)+1+len(ch), y, ']', nil, *style)
		// spacer
		//s.SetContent(x+int(i-tapeOffset)*(cellSize+1)+1 + cellSize - len(ch), y, ' ', nil, *style)
	}
	// draw head arrow on next line if head within width
	if tape.Head() >= tapeOffset && tape.Head() < tapeOffset+tapeLen {
		arrowX := x + int(tape.Head()-tapeOffset)*(cellSize+3) + 1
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
	// Title
	drawText(t.screen, t.offsetKey, termLine, &t.style, "Turing Machine Viewer (Space=manual, A=automatic, +/-=increase/decrease speed, :{string}=Write string to input tape, Esc/Q/Ctrl-C=quit)")
	termLine += 1
	{
		drawText(t.screen, t.offsetKey, termLine, &t.style, "Clock:")
		freq_hz := float64(1*time.Second) / float64(t.stepInterval/time.Nanosecond)
		interval_ns := t.stepInterval / time.Nanosecond
		drawText(t.screen, t.offsetValue, termLine, &t.style, fmt.Sprintf("%fHz (interval: %dns)", freq_hz, interval_ns))
		termLine += 1
	}

	// States line
	drawText(t.screen, t.offsetKey, termLine, &t.style, "State: ")
	if t.tm.GetState().IsTerminating() {
		drawText(t.screen, t.offsetValue, termLine, &t.style, string(t.tm.GetState().ID())+" (terminating)")
	} else {
		drawText(t.screen, t.offsetValue, termLine, &t.style, string(t.tm.GetState().ID()))
	}
	termLine += 3

	// Determine tape width based on terminal width
	cellWidth := 4 // "[x] "
	maxCells := turing.CellIndex((w - 20) / cellWidth)
	if maxCells < 8 {
		maxCells = 8
	}
	if maxCells > 40 {
		maxCells = 40
	}
	// Input tape
	drawText(t.screen, t.offsetKey, termLine, &t.style, fmt.Sprintf("Input [%s]:  ", t.tm.Input.Min().String()))
	drawTape(t.screen, t.offsetValue, termLine, t.tm.Input, &t.style, &t.highlight, t.tm.Input.Min()-maxCells/2, maxCells, t.cellSize)
	termLine += 3
	// Working tape
	for i, _ := range t.tm.Working {
		drawText(t.screen, t.offsetKey, termLine, &t.style, fmt.Sprintf("Working #%d [%s]:", 1+i, t.tm.Working[i].Min().String()))
		drawTape(t.screen, t.offsetValue, termLine, t.tm.Working[i], &t.style, &t.highlight, t.tm.Working[i].Min()-maxCells/2, maxCells, t.cellSize)
		termLine += 1
	}
	termLine += 2

	// Output tape
	drawText(t.screen, t.offsetKey, termLine, &t.style, fmt.Sprintf("Output [%s]: ", (t.tm.Output.Max()-maxCells).String()))
	drawTape(t.screen, t.offsetValue, termLine, t.tm.Output, &t.style, &t.highlight, t.tm.Output.Max()-maxCells, maxCells, t.cellSize)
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

	var terminated, illegalState, isManual, stdinStateIsCmd bool
	isManual = true
	stdinStateIsCmd = true
	var stdinString string
	for {
		if terminated || illegalState {
			// In case of program stop, switch to manual
			isManual = true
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
							isManual = false
						case 'q', 'Q':
							screen.Fini()
							return
						case ' ':
							if !isManual {
								// First ' ' causes switch to manual
								isManual = true
							} else {
								termState.prepareScreen()
								// All ' ' thereafter step a single cycle
								_, terminated, illegalState = tm.ClockCycle()
								termState.renderScreen()
							}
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
			if !isManual {
				// auto-step if not halted
				termState.prepareScreen()
				_, terminated, illegalState = tm.ClockCycle()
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

	drawText(t.termState.screen, t.termState.offsetKey, 3, &t.termState.style, "Transition:")
	drawText(t.termState.screen, t.termState.offsetValue, 3, &t.termState.style, str)
}

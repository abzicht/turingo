// Author: Abzicht (https://github.com/abzicht)

package term

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/abzicht/goturing/turing"
	"github.com/gdamore/tcell/v2"
)

// Render string
func drawText(s tcell.Screen, x, y int, style tcell.Style, text string) {
	for i, r := range text {
		s.SetContent(x+i, y, r, nil, style)
	}
}

// Render tape
func drawTape[F turing.CellValue](s tcell.Screen, x, y int, tape *turing.Tape[F], style, headStyle tcell.Style, tapeOffset, tapeLen turing.CellIndex) {
	// tapeLen = number of visible cells
	for i := tapeOffset; i < tapeOffset+tapeLen; i++ {
		ch := tape.ReadAt(i).String()
		// Draw cell like [x]
		s.SetContent(x+int(i-tapeOffset)*4+0, y, '[', nil, style)
		if i == tape.Head() {
			s.PutStrStyled(x+int(i-tapeOffset)*4+1, y, ch, headStyle)
		} else {
			s.PutStrStyled(x+int(i-tapeOffset)*4+1, y, ch, style)
		}
		s.SetContent(x+int(i-tapeOffset)*4+2, y, ']', nil, style)
		// spacer
		s.SetContent(x+int(i-tapeOffset)*4+3, y, ' ', nil, style)
	}
	// draw head arrow on next line if head within width
	if tape.Head() >= tapeOffset && tape.Head() < tapeOffset+tapeLen {
		arrowX := x + int(tape.Head()-tapeOffset)*4 + 1
		s.SetContent(arrowX, y+1, '🡱', nil, headStyle)
	}
}

// Render entire screen
func renderScreen[IF, OF, F turing.CellValue](s tcell.Screen, tm *turing.TuringMachine[IF, OF, F]) {
	/* 1: Title
	 * 2:
	 * 3: State: ####
	 * 4:
	 * 5: Input: []
	 * 8: Working: []
	 * ...
	 * x: Output: []
	 */
	offsetKey := 0
	offsetValue := 20
	s.Clear()
	w, _ := s.Size()
	style := tcell.StyleDefault.Foreground(tcell.ColorWhite)
	highlight := tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)

	termLine := 1
	// Title
	drawText(s, offsetKey, termLine, style, "Turing Machine Viewer (Space=manual, A=automatic, Esc/Q/Ctrl-C=quit)")
	termLine += 2

	// States line
	drawText(s, offsetKey, termLine, style, "State: ")
	if tm.GetState().IsTerminating() {
		drawText(s, offsetValue, termLine, highlight, string(tm.GetState().ID())+" (terminating)")
	} else {
		drawText(s, offsetValue, termLine, highlight, string(tm.GetState().ID()))
	}
	//for i, st := range tm.States {
	//	stText := st
	//	if i == tm.CurrentState {
	//		drawText(s, x, 3, highlight, stText)
	//	} else {
	//		drawText(s, x, 3, style, stText)
	//	}
	//	x += len(stText) + 3
	//}

	// Determine tape width based on terminal width
	cellWidth := 4 // "[x] "
	maxCells := turing.CellIndex((w - 20) / cellWidth)
	if maxCells < 8 {
		maxCells = 8
	}
	if maxCells > 40 {
		maxCells = 40
	}
	termLine += 2
	// Input tape
	drawText(s, offsetKey, termLine, style, fmt.Sprintf("Input [%s]:  ", tm.Input.Min().String()))
	drawTape(s, offsetValue, termLine, tm.Input, style, highlight, tm.Input.Min()-maxCells/2, maxCells)
	termLine += 3
	// Working tape
	for i, _ := range tm.Working {
		drawText(s, offsetKey, termLine, style, fmt.Sprintf("Working #%d [%s]:", 1+i, tm.Working[i].Min().String()))
		drawTape(s, offsetValue, termLine, tm.Working[i], style, highlight, tm.Working[i].Min()-maxCells/2, maxCells)
		termLine += 1
	}
	termLine += 2

	// Output tape
	drawText(s, offsetKey, termLine, style, fmt.Sprintf("Output [%s]: ", tm.Output.Min().String()))
	drawTape(s, offsetValue, termLine, tm.Output, style, highlight, tm.Output.Min()-maxCells/2, maxCells)
	termLine += 3
	// Footer/status
	//	status := "state: " + tm.States[tm.CurrentState]
	//	if tm.Halted {
	//		status += " (HALT)"
	//	}
	//	drawText(s, 1, termLine, style, status)

	s.Show()
}

func TermRunTuringMachine[IF, OF, F turing.CellValue](tm *turing.TuringMachine[IF, OF, F]) {
	// Init tcell screen
	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("creating screen: %v", err)
	}
	if err := s.Init(); err != nil {
		log.Fatalf("init screen: %v", err)
	}
	defer s.Fini()

	// Handle Ctrl-C to ensure tcell cleans up
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() {
		<-sig
		s.Fini()
		os.Exit(0)
	}()

	// Initial render
	renderScreen(s, tm)

	// Event loop
	evtCh := make(chan tcell.Event, 10)
	go func() {
		for {
			evtCh <- s.PollEvent()
		}
	}()

	ticker := time.NewTicker(1 * time.Millisecond)
	defer ticker.Stop()

	var terminated, illegalState, isManual bool
	for {
		if terminated || illegalState {
			return
		}
		select {
		case ev := <-evtCh:
			switch tev := ev.(type) {
			case *tcell.EventKey:
				switch tev.Key() {
				case tcell.KeyEsc:
					s.Fini()
					return
				case tcell.KeyCtrlC:
					s.Fini()
					return
				case tcell.KeyRune:
					switch tev.Rune() {
					case 'a', 'A':
						isManual = false
					case 'q', 'Q':
						s.Fini()
						return
					case ' ':
						if !isManual {
							// First ' ' causes switch to manual
							isManual = true
						} else {
							// All ' ' thereafter step a single cycle
							_, terminated, illegalState = tm.ClockCycle()
							renderScreen(s, tm)
						}
					}
				}
			case *tcell.EventResize:
				s.Sync()
				renderScreen(s, tm)
			}
		case <-ticker.C:
		}
		if !isManual {
			// auto-step if not halted
			_, terminated, illegalState = tm.ClockCycle()
			renderScreen(s, tm)
		}
	}
}

package turing

// TapeLogger: Logger for tape updates
type TapeLogger[F CellValue] interface {
	LogRead(*Tape[F], CellIndex, *Cell[F])
	LogWrite(*Tape[F], CellIndex, *Cell[F], *Cell[F])
	LogMove(*Tape[F], CellIndex, CellIndex)
}

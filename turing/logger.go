package turing

// TapeLogger: Logger for tape updates
type TapeLogger[F FieldValue] interface {
	LogRead(*Tape[F], FieldIndex, *Field[F])
	LogWrite(*Tape[F], FieldIndex, *Field[F], *Field[F])
	LogMove(*Tape[F], FieldIndex, FieldIndex)
}

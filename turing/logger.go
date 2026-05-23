package turing

// BandLogger: Logger for band updates
type BandLogger[F FieldValue] interface {
	LogRead(*Band[F], FieldIndex, *Field[F])
	LogWrite(*Band[F], FieldIndex, *Field[F], F)
	LogMove(*Band[F], FieldIndex, BandDirection)
}

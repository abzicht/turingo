package turing

// BandLogger: Logger for band updates
type BandLogger interface {
	LogRead(Band[FieldValue], FieldIndex, Field[FieldValue])
	LogWrite(Band[FieldValue], FieldIndex, Field[FieldValue], FieldValue)
}

package turingo

import (
	"io"
	"os"
	"path/filepath"

	"github.com/abzicht/llog"
)

// Implements ParserFileReader using OS functions. I.e., files are opened by
// the OS.
type FileReaderOs struct {
	files map[*os.File]bool
}

func NewFileReaderOs() *FileReaderOs {
	f := new(FileReaderOs)
	f.files = make(map[*os.File]bool, 1)
	return f
}

func (f *FileReaderOs) Open(path string) (io.Reader, error) {
	file, err := os.Open(path)
	f.files[file] = true
	return file, err
}
func (f *FileReaderOs) Close(reader io.Reader) error {
	switch reader.(type) {
	case *os.File:
		var file *os.File = reader.(*os.File)
		_, ok := f.files[file]
		if !ok {
			return nil
		}
		delete(f.files, file)
		return file.Close()
	}
	return nil
}

func (f *FileReaderOs) FindIncludeFile(filePath string, includeDirectories ...string) string {
	var joinedFilePath string
	foundFile := false
	for _, dir := range includeDirectories {
		joinedFilePath = filepath.Join(dir, filePath)
		_, err := os.Stat(joinedFilePath)
		if !os.IsNotExist(err) {
			foundFile = true
			break
		}
	}
	if !foundFile {
		llog.Panicf("Could not find included file \"%s\"\n", filePath)
	}
	return joinedFilePath
}

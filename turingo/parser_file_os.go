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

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
package turingo_plugins

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/abzicht/llog"
)

type FileReaderWebFileName string
type FileReaderWebFileContent string

// Implements turingo.ParserFileReader for virtual "files" held, e.g., in
// browser memory.
type FileReaderWeb struct {
	files map[FileReaderWebFileName]FileReaderWebFileContent
}

func NewFileReaderWeb() *FileReaderWeb {
	f := new(FileReaderWeb)
	f.files = make(map[FileReaderWebFileName]FileReaderWebFileContent, 1)
	return f
}
func (f *FileReaderWeb) SetFile(path string, content string) {
	f.files[FileReaderWebFileName(path)] = FileReaderWebFileContent(content)
}

func (f *FileReaderWeb) Open(path string) (io.Reader, error) {
	content, ok := f.files[FileReaderWebFileName(path)]
	if !ok {
		return nil, errors.New(fmt.Sprintf("File %s is missing", path))
	}
	return strings.NewReader(string(content)), nil
}

func (f *FileReaderWeb) Close(reader io.Reader) error {
	return nil
}

func (f *FileReaderWeb) FindIncludeFile(filePath string, includeDirectories ...string) string {
	var joinedFilePath string
	foundFile := false
	for _, dir := range includeDirectories {
		joinedFilePath = filepath.Join(dir, filePath)
		_, ok := f.files[FileReaderWebFileName(joinedFilePath)]
		if ok {
			foundFile = true
			break
		}
	}
	if !foundFile {
		llog.Panicf("Could not find included file \"%s\"\n", filePath)
	}
	return joinedFilePath
}

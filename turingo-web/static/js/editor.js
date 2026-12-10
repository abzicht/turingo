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
const program = document.querySelector('#program');
const message = document.querySelector('#message');
const fileTabs = document.querySelector('#file-tabs');
const entryFile = document.querySelector('#entry-file');
const initialFilesElement = document.querySelector('#initial-files');

const files = new Map(Object.entries(JSON.parse(initialFilesElement.textContent)));
let activeFile = initialFilesElement.dataset.entryFile;
if (!files.has(activeFile)) activeFile = files.keys().next().value;
program.value = files.get(activeFile);

function saveActiveFile() {
  files.set(activeFile, program.value);
}

function showFile(name) {
  saveActiveFile();
  activeFile = name;
  program.value = files.get(name);
  renderFiles();
  program.focus();
}

function escapeHTML(value) {
  const element = document.createElement('span');
  element.textContent = value;
  return element.innerHTML;
}

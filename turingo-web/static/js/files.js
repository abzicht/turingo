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
const addFileButton = document.querySelector('#add-file');
const uploadFilesButton = document.querySelector('#upload-files');
const fileUploadInput = document.querySelector('#file-upload-input');

function renderFiles() {
  const selectedEntry = entryFile.value;
  fileTabs.innerHTML = [...files.keys()].map((name) => {
    const selected = name === activeFile;
    const remove = files.size > 1 ? `<button class="remove-file" type="button" data-remove="${escapeHTML(name)}" aria-label="Remove ${escapeHTML(name)}">×</button>` : '';
    return `<div class="file-tab${selected ? ' active' : ''}"><button type="button" role="tab" aria-selected="${selected}" data-file="${escapeHTML(name)}">${escapeHTML(name)}</button>${remove}</div>`;
  }).join('');
  entryFile.innerHTML = [...files.keys()].map((name) => `<option value="${escapeHTML(name)}">${escapeHTML(name)}</option>`).join('');
  entryFile.value = files.has(selectedEntry) ? selectedEntry : activeFile;
}

function addFile() {
  const name = window.prompt('Name for the new file (for example, helpers.tm):', 'helpers.tm');
  if (name === null) return;
  const fileName = name.trim();
  if (!fileName) return;
  if (files.has(fileName)) {
    message.textContent = `A file named ${fileName} already exists.`;
    message.dataset.status = 'error';
    return;
  }
  saveActiveFile();
  files.set(fileName, '');
  activeFile = fileName;
  renderFiles();
  program.value = '';
  program.focus();
}

fileTabs.addEventListener('click', (event) => {
  const removeName = event.target.dataset.remove;
  if (removeName) {
    const wasEntry = entryFile.value === removeName;
    files.delete(removeName);
    if (activeFile === removeName) activeFile = files.keys().next().value;
    if (wasEntry) entryFile.value = activeFile;
    program.value = files.get(activeFile);
    renderFiles();
    return;
  }
  const name = event.target.dataset.file;
  if (name && name !== activeFile) showFile(name);
});

addFileButton.addEventListener('click', addFile);
uploadFilesButton.addEventListener('click', () => fileUploadInput.click());
fileUploadInput.addEventListener('change', async () => {
  const uploadedFiles = [...fileUploadInput.files];
  fileUploadInput.value = '';
  if (!uploadedFiles.length) return;

  try {
    saveActiveFile();
    const contents = await Promise.all(uploadedFiles.map(async (file) => ({
      name: file.name,
      content: await file.text(),
    })));
    const added = [];
    const skipped = [];
    for (const file of contents) {
      if (!file.name || files.has(file.name)) {
        skipped.push(file.name || 'unnamed file');
        continue;
      }
      files.set(file.name, file.content);
      added.push(file.name);
    }
    if (added.length) {
      activeFile = added[0];
      program.value = files.get(activeFile);
      renderFiles();
      program.focus();
    }
    const skippedMessage = skipped.length ? ` Skipped existing file${skipped.length === 1 ? '' : 's'}: ${skipped.join(', ')}.` : '';
    message.textContent = `Added ${added.length} file${added.length === 1 ? '' : 's'}.${skippedMessage}`;
    message.dataset.status = skipped.length ? 'error' : '';
  } catch (error) {
    message.textContent = `Could not read selected files: ${error.message}`;
    message.dataset.status = 'error';
  }
});

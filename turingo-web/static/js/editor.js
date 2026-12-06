const program = document.querySelector('#program');
const message = document.querySelector('#message');
const fileTabs = document.querySelector('#file-tabs');
const entryFile = document.querySelector('#entry-file');
const initialFilesElement = document.querySelector('#initial-files');

const files = new Map(Object.entries(JSON.parse(initialFilesElement.textContent)));
let activeFile = initialFilesElement.dataset.entryFile;
if (!files.has(activeFile)) activeFile = files.keys().next().value;
program.value = files.get(activeFile);

let stepCount = 0;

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

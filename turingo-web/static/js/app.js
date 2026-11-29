const program = document.querySelector('#program');
const input = document.querySelector('#input');
const limit = document.querySelector('#limit');
const runButton = document.querySelector('#run');
const message = document.querySelector('#message');
const tapes = document.querySelector('#tapes');
const fileTabs = document.querySelector('#file-tabs');
const addFileButton = document.querySelector('#add-file');
const uploadFilesButton = document.querySelector('#upload-files');
const fileUploadInput = document.querySelector('#file-upload-input');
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

function escapeHTML(value) {
  const element = document.createElement('span');
  element.textContent = value;
  return element.innerHTML;
}

function render(result) {
  const detail = result.error ? ` — ${result.error}` : '';
  message.textContent = `${result.status.replace('-', ' ')} after ${result.steps ?? 0} steps${detail}`;
  message.dataset.status = result.status;
  tapes.innerHTML = (result.tapes || []).map((tape) => {
    const cells = tape.cells.map((value, offset) => {
      const index = tape.start + offset;
      const head = index === tape.head ? ' head' : '';
      return `<span class="cell${head}" title="cell ${index}">${escapeHTML(value)}</span>`;
    }).join('');
    return `<article class="tape"><h2>${escapeHTML(tape.name)}</h2><div class="cells">${cells}</div><small>head: ${tape.head}</small></article>`;
  }).join('');
}

function runTuringMachine() {
  try {
    saveActiveFile();
    render(JSON.parse(window.turingoRun(Object.fromEntries(files), entryFile.value, input.value, Number(limit.value))));
  } catch (error) {
    render({ status: 'error', error: error.message });
  }
}

window.turingoWasmReady = () => {
  runButton.disabled = false;
  runButton.textContent = 'Run program';
  message.textContent = 'Ready to simulate locally.';
};

runButton.addEventListener('click', runTuringMachine);
program.addEventListener('keydown', (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') runTuringMachine();
});

renderFiles();

const go = new Go();
WebAssembly.instantiateStreaming(fetch('/build/turingo.wasm'), go.importObject)
  .then(({ instance }) => go.run(instance))
  .catch(async () => {
    // Helpful for static hosts that serve wasm with a generic MIME type.
    const response = await fetch('/build/turingo.wasm');
    const bytes = await response.arrayBuffer();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(instance);
  })
  .catch((error) => {
    message.textContent = `Could not start WebAssembly: ${error.message}`;
    message.dataset.status = 'error';
  });

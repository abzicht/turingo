const program = document.querySelector('#program');
const input = document.querySelector('#input');
const limit = document.querySelector('#limit');
const tmRunButton = document.querySelector('#tm-run');
const tmStepButton = document.querySelector('#tm-step');
const tmResetButton = document.querySelector('#tm-reset');
const tmStepCounterMsg = document.querySelector('#step-counter-msg');
const tmStepCounter = document.querySelector('#step-counter');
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

let stepCount = 0;

// Store content from editor into selected file
function saveActiveFile() {
  files.set(activeFile, program.value);
}

// Put file into foreground (and load its content into editor)
function showFile(name) {
  saveActiveFile();
  activeFile = name;
  program.value = files.get(name);
  renderFiles();
  program.focus();
}

// 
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
  stepCount = result.steps;
  const isError = "error" == result.status;
  if (!isError) {
    tmStepCounter.innerHTML = stepCount;
    tmStepCounterMsg.classList.remove("hidden");
  }
  const detail = result.error ? ` — ${result.error}` : '';
  message.textContent = `${result.status.replace('-', ' ')}${detail}`;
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

// When selecting a different entrypoint, then do a reset!
entryFile.addEventListener('change', (event) => {
  resetTuringMachine();
});

// Reset the editor such that it recompiles before next execution
async function resetTuringMachine() {
  tmResetButton.disabled = true;
  tmRunButton.textContent = 'Run';
  render({"status":"reset", "steps":0})
}

// Perform a single clock cycle
async function stepTuringMachine() {
  render(await runTuringMachineSub(Number(1)));
}

// Run the turing machine. If "limit" has an integer value, only run as many
// clock cycles.
async function runTuringMachine() {
  render(await runTuringMachineSub(Number(limit.value)));
}

// If no step was yet performed, compile the turing machine. Then run
// "numSteps" clock cycles.
async function runTuringMachineSub(numSteps) {
  try {
    if(0 == stepCount) {
      let compileResult = await compileTuringMachine();
      if (compileResult.error) {
        render(compileResult);
        return;
      }
    }
    let result = JSON.parse(await window.turingoRun(entryFile.value, input.value, numSteps));
    if ("error" != result.status) {
      tmRunButton.textContent = 'Continue';
    }
    input.value = ""; // Input values were applied, clear field so that it isn't applied twice
    return result;
  } catch (error) {
    return({ status: 'error', error: error.message });
  }
}

// May return an error that should be rendered
async function compileTuringMachine() {
  saveActiveFile();
  tmResetButton.disabled = false;
  return JSON.parse(window.turingoCompile(Object.fromEntries(files), entryFile.value));
}

window.turingoWasmReady = () => {
  tmRunButton.disabled = false;
  tmRunButton.textContent = 'Run';
  tmStepButton.disabled = false;
  message.textContent = 'Simulation ready.';
};

tmRunButton.addEventListener('click', runTuringMachine);
tmStepButton.addEventListener('click', stepTuringMachine);
tmResetButton.addEventListener('click', resetTuringMachine);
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

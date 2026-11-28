const program = document.querySelector('#program');
const input = document.querySelector('#input');
const limit = document.querySelector('#limit');
const runButton = document.querySelector('#run');
const message = document.querySelector('#message');
const tapes = document.querySelector('#tapes');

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

function execute() {
  try {
    render(JSON.parse(window.turingoRun(program.value, input.value, Number(limit.value))));
  } catch (error) {
    render({ status: 'error', error: error.message });
  }
}

window.turingoReady = () => {
  runButton.disabled = false;
  runButton.textContent = 'Run program';
  message.textContent = 'Ready to simulate locally.';
};

runButton.addEventListener('click', execute);
program.addEventListener('keydown', (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') execute();
});

const go = new Go();
WebAssembly.instantiateStreaming(fetch('build/turingo.wasm'), go.importObject)
  .then(({ instance }) => go.run(instance))
  .catch(async () => {
    // Helpful for static hosts that serve wasm with a generic MIME type.
    const response = await fetch('build/turingo.wasm');
    const bytes = await response.arrayBuffer();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(instance);
  })
  .catch((error) => {
    message.textContent = `Could not start WebAssembly: ${error.message}`;
    message.dataset.status = 'error';
  });

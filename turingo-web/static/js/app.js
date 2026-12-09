window.turingoWasmReady = async () => {
  tmRunButton.disabled = false;
  tmRunButton.textContent = 'Run';
  tmStepButton.disabled = false;
  const compileResult = await compileTuringMachine();
  renderGraph(compileResult.graphresult);
  if (S_ERROR == compileResult.status) {
    message.textContent = compileResult.error;
    message.dataset.status = 'error';
  } else {
    message.textContent = 'Simulation ready.';
  }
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
    const response = await fetch('/build/turingo.wasm');
    const bytes = await response.arrayBuffer();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(instance);
  })
  .catch((error) => {
    message.textContent = `Could not start WebAssembly: ${error.message}`;
    message.dataset.status = 'error';
  });

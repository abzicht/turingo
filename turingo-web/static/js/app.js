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
    message.dataset.status = '';
  }
};

tmRunButton.addEventListener('click', runTuringMachine);
tmStepButton.addEventListener('click', stepTuringMachine);
tmResetButton.addEventListener('click', resetTuringMachine);
tmStopButton.addEventListener('click', stopTuringMachine);
program.addEventListener('keydown', (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') runTuringMachine();
});
clockSpeed.addEventListener('change', reportClockSpeed);

reportClockSpeed();
renderFiles();

const go = new Go();
const wasmURL = document.querySelector('#initial-files')?.dataset.wasmUrl || 'build/turingo.wasm';
WebAssembly.instantiateStreaming(fetch(wasmURL), go.importObject)
  .then(({ instance }) => go.run(instance))
  .catch(async () => {
    const response = await fetch(wasmURL);
    const bytes = await response.arrayBuffer();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(instance);
  })
  .catch((error) => {
    message.textContent = `Could not start WebAssembly: ${error.message}`;
    message.dataset.status = 'error';
  });

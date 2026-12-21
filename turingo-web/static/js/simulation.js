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
const input = document.querySelector('#input');
const limit = document.querySelector('#limit');
const clockSpeed = document.querySelector('#clock-speed');
const clockSpeedReport = document.querySelector('#clock-speed-report');
let clockTimer;
const tmRunButton = document.querySelector('#tm-run');
const tmStepButton = document.querySelector('#tm-step');
const tmResetButton = document.querySelector('#tm-reset');
const tmStopButton = document.querySelector('#tm-stop');
const tmMachineStats = document.querySelector('#machine-stats');
const tmStepCounter = document.querySelector('#step-counter');
const currentState = document.querySelector('#current-state');
const currentTransition = document.querySelector('#current-transition');
const tapes = document.querySelector('#tapes');
const includeDirsElement = document.querySelector('#include-dirs');
const includeDirs = includeDirsElement ? JSON.parse(includeDirsElement.textContent || '[]') || [] : [];

// see consts in callbacks.go
const S_SUCCESS          = "success";
const S_ERROR            = "error";
const S_STEP_LIMIT       = "step-limit";
const S_TM_TERMINATED    = "terminated";
const S_TM_ILLEGAL_STATE = "illegal-state";

let stepCount = 0;

function render(result) {
  const isError = S_ERROR == result.status;
  if (!isError) {
    stepCount = result.steps;
    tmStepCounter.innerHTML = stepCount;
    if(result.transition) {
      currentTransition.textContent = (currentState.textContent || "main") + ' ' + result.transition;
    } else {
      currentTransition.textContent = '—';
    }
    currentState.textContent = result.state || "main";
    tmMachineStats.classList.remove("hidden");
  }
  switch(result.status) {
    case S_TM_TERMINATED:
      tmRunButton.disabled = true;
      tmStepButton.disabled = true;
      tmStopButton.disabled  = true;
      break;
  }
  const detail = result.error ? ` — ${result.error}` : '';
  message.textContent = `${result.status.replace('-', ' ')}${detail}`;
  message.dataset.status = result.status;
  const tapeNamespaces = new Map();
  for (const tape of result.tapes || []) {
    const namespace = tape.namespace || tape.name;
    if (!tapeNamespaces.has(namespace)) tapeNamespaces.set(namespace, []);
    tapeNamespaces.get(namespace).push(tape);
  }
  tapes.innerHTML = [...tapeNamespaces].map(([namespace, namespaceTapes]) => {
    const tapeCards = namespaceTapes.map((tape) => {
      const cells = tape.cells.map((value, offset) => {
        const index = tape.start + offset;
        const head = index === tape.head ? ' head' : '';
        const empty = value === '#' ? ' empty' : '';
        return `<span class="cell${head}${empty}" title="cell ${index}">${escapeHTML(value)}</span>`;
      }).join('');
      return `<article class="tape"><h3>${escapeHTML(tape.name)}</h3><div class="cells">${cells}</div><small>Head: ${tape.head}</small></article>`;
    }).join('');
    if (namespaceTapes.length === 1) return tapeCards;
    return `<section class="tape-namespace" aria-labelledby="tape-namespace-${escapeHTML(namespace)}"><h2 id="tape-namespace-${escapeHTML(namespace)}">${escapeHTML(namespace)}</h2><div class="tape-namespace-list">${tapeCards}</div></section>`;
  }).join('');
}

function reportClockSpeed() {
  let interval = clockIntervalFloat();
  let hertz_str;
  if(interval !== 0) {
    let hertz = (1000/interval).toFixed(2);
    hertz_str = hertz + " Hz";
  } else {
    hertz_str = '∞';
  }
  clockSpeedReport.textContent = '(' + hertz_str + ')';
}

function clockIntervalFloat() {
  return (clockSpeed.max - clockSpeed.value)**1.6;
}
function clockInterval() {
  return Math.round(clockIntervalFloat());
}

async function resetTuringMachine() {
  stopTuringMachine();
  tmResetButton.disabled = true;
  tmStopButton.disabled  = true;
  tmRunButton.disabled  = false;
  tmStepButton.disabled = false;
  tmRunButton.textContent = 'Run';
  renderGraph(null);
  render({"status":"reset", "steps":0});
}

async function stepTuringMachine() {
  render(await runTuringMachineSub(Number(1)));
}

function stopTuringMachine() {
  if(clockTimer) {
    clearInterval(clockTimer);
    tmStopButton.disabled = true;
    tmRunButton.disabled  = false;
    tmStepButton.disabled = false;
  }
  clockTimer = undefined;
}

async function runTuringMachine() {
  tmStopButton.disabled = false;
  tmStepButton.disabled = true;
  tmRunButton.disabled = true;
  if(clockSpeed.value === clockSpeed.max) {
    // At max speed, we don't register intervals
    return render(await runTuringMachineSub(Number(limit.value)));
  } else {
    if(clockTimer) {
      // already registered, cannot register twice.
      return;
    }
    let i = 0;
    clockTimer = setInterval(async () => {
      if(limit.value && i >= limit.value) {
        stopTuringMachine();
        return;
      }
      render(await runTuringMachineSub(Number(1)));
      i++;
    }, clockInterval());
  }
}

async function runTuringMachineSub(numSteps) {
  try {
    if (stepCount === 0) {
      const compileResult = await compileTuringMachine();
      renderGraph(compileResult.graphresult);
      if (S_ERROR == compileResult.status) {
        render(compileResult);
        return;
      }
    }
    const result = JSON.parse(await window.turingoRun(entryFile.value, input.value, numSteps));
    updateGraphActivity(result.graphresult, result.state);
    if (result.status !== "error") tmRunButton.textContent = 'Continue';
    input.value = "";
    return result;
  } catch (error) {
    return { status: 'error', error: error.message };
  }
}

async function compileTuringMachine() {
  saveActiveFile();
  tmResetButton.disabled = false;
  return JSON.parse(window.turingoCompile(Object.fromEntries(files), entryFile.value, includeDirs));
}

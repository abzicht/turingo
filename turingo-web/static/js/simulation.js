const input = document.querySelector('#input');
const limit = document.querySelector('#limit');
const tmRunButton = document.querySelector('#tm-run');
const tmStepButton = document.querySelector('#tm-step');
const tmResetButton = document.querySelector('#tm-reset');
const tmStepCounterMsg = document.querySelector('#step-counter-msg');
const tmStepCounter = document.querySelector('#step-counter');
const tapes = document.querySelector('#tapes');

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

entryFile.addEventListener('change', () => resetTuringMachine());

async function resetTuringMachine() {
  tmResetButton.disabled = true;
  tmRunButton.textContent = 'Run';
  renderGraph(null);
  render({"status":"reset", "steps":0});
}

async function stepTuringMachine() {
  render(await runTuringMachineSub(Number(1)));
}

async function runTuringMachine() {
  render(await runTuringMachineSub(Number(limit.value)));
}

async function runTuringMachineSub(numSteps) {
  try {
    if (stepCount === 0) {
      const compileResult = await compileTuringMachine();
      renderGraph(compileResult.graphresult);
      if (compileResult.error) {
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
  return JSON.parse(window.turingoCompile(Object.fromEntries(files), entryFile.value));
}

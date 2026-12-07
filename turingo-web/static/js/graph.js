const stateGraph = document.querySelector('#state-graph');
const stateGraphHeading = document.querySelector('#state-graph-heading');
const stateGraphBack = document.querySelector('#state-graph-back');
let stateGraphInstance;
let currentGraph;

function renderGraph(graph) {
  if (graph.graph) {
    currentGraph = graph.graph;
  }
  renderNamespaceGraph();
}

function renderNamespaceGraph() {
  stateGraphHeading.textContent = 'Program state graph';
  stateGraphBack.classList.add('hidden');
  renderCytoscape(currentGraph ? currentGraph.states : [], currentGraph ? currentGraph.edges : [], true);
}

function renderNamespaceSubgraph(namespace) {
  const subgraph = (currentGraph.subgraphs || []).find((candidate) => candidate.id === namespace);
  if (!subgraph) return;
  stateGraphHeading.textContent = `States in namespace “${namespace}”`;
  stateGraphBack.classList.remove('hidden');
  renderCytoscape(subgraph.states, subgraph.edges, false);
}

function renderCytoscape(nodes, edges, namespaceOverview) {
  if (stateGraphInstance) {
    stateGraphInstance.destroy();
    stateGraphInstance = undefined;
  }
  if (!nodes.length) {
    stateGraph.innerHTML = '<p>No program states to display.</p>';
    return;
  }
  if (typeof cytoscape !== 'function') {
    stateGraph.innerHTML = '<p>Could not load the graph renderer.</p>';
    return;
  }

  stateGraph.innerHTML = '';
  stateGraphInstance = cytoscape({
    container: stateGraph,
    elements: [
      ...nodes.map((state) => ({
        data: {
          id: state.id,
          label: state.id,
          ...(state.terminating ? { terminating: true } : {}),
        },
      })),
      ...edges.map((edge, index) => ({
        data: { id: `transition-${index}`, source: edge.from, target: edge.to, label: edge.label },
      })),
    ],
    style: [
      {
        selector: 'node',
        style: {
          'background-color': '#263653',
          'border-color': '#61d4b3',
          'border-width': 2,
          color: '#e7edf9',
          label: 'data(label)',
          'font-family': 'ui-monospace, monospace',
          'font-size': 12,
          'text-valign': 'center',
          'text-halign': 'center',
          'text-wrap': 'wrap',
          'text-max-width': 100,
          width: namespaceOverview ? 100 : 80,
          height: namespaceOverview ? 55 : 45,
          shape: 'round-rectangle',
        },
      },
      {
        selector: 'node[terminating]',
        style: { 'background-color': '#61d4b3', color: '#06150f' },
      },
      {
        selector: 'edge',
        style: {
          'curve-style': 'bezier',
          'line-color': '#7185a5',
          'target-arrow-color': '#7185a5',
          'target-arrow-shape': 'triangle',
          label: 'data(label)',
          color: '#c4cee0',
          'font-family': 'ui-monospace, monospace',
          'font-size': 10,
          'text-background-color': '#111a2e',
          'text-background-opacity': 1,
          'text-background-padding': 2,
          'text-wrap': 'wrap',
          'text-max-width': 180,
          width: 2,
        },
      },
      {
        selector: ':selected',
        style: { 'overlay-color': '#61d4b3', 'overlay-opacity': 0.18 },
      },
    ],
  });

  stateGraphInstance.on('tap', 'edge', (event) => {
    message.textContent = event.target.data('label');
    message.dataset.status = '';
  });
  if (namespaceOverview) {
    stateGraphInstance.on('tap', 'node', (event) => renderNamespaceSubgraph(event.target.id()));
  }
  stateGraphInstance.layout({
    name: 'cose',
    animate: true,
    fit: true,
    padding: 40,
    idealEdgeLength: namespaceOverview ? 180 : 140,
    nodeRepulsion: 8000,
    gravity: 0.25,
  }).run();
}

stateGraphBack.addEventListener('click', renderNamespaceGraph);

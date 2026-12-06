const stateGraph = document.querySelector('#state-graph');
let stateGraphInstance;

function renderGraph(graph) {
  if (stateGraphInstance) {
    stateGraphInstance.destroy();
    stateGraphInstance = undefined;
  }
  if (!graph || !graph.states || !graph.states.length) {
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
      ...graph.states.map((state) => ({
        data: {
          id: state.id,
          label: state.id,
          ...(state.terminating ? { terminating: true } : {}),
        },
      })),
      ...graph.edges.map((edge, index) => ({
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
          width: 70,
          height: 45,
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
  stateGraphInstance.layout({
    name: 'cose',
    animate: true,
    fit: true,
    padding: 40,
    idealEdgeLength: 140,
    nodeRepulsion: 8000,
    gravity: 0.25,
  }).run();
}

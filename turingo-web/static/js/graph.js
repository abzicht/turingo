const stateGraph = document.querySelector('#state-graph');
const stateGraphHeading = document.querySelector('#state-graph-heading');
const stateGraphBack = document.querySelector('#state-graph-back');
const stateGraphTransitions = document.querySelector('#state-graph-transitions');
const stateGraphTransitionList = document.querySelector('#state-graph-transition-list');
let stateGraphInstance;
let currentGraph;
let currentViewNamespace;
let activeNamespace;
let activeState;

function renderGraph(graphResult) {
  if (graphResult && graphResult.graph) currentGraph = graphResult.graph;
  activeNamespace = graphResult && graphResult.namespace;
  activeState = undefined;
  renderNamespaceGraph();
}

function updateGraphActivity(graphResult, state) {
  if (!graphResult || !currentGraph) return;
  activeNamespace = graphResult.namespace || activeNamespace;
  activeState = state;

  if (currentViewNamespace) {
    if (currentViewNamespace === activeNamespace) {
      colorActiveNode(activeState);
    } else {
      renderNamespaceGraph();
    }
    return;
  }
  colorActiveNode(activeNamespace);
}

function renderNamespaceGraph() {
  currentViewNamespace = undefined;
  stateGraphHeading.textContent = 'Program state graph';
  stateGraphBack.classList.add('hidden');
  renderCytoscape(currentGraph ? currentGraph.states : [], currentGraph ? currentGraph.edges : [], true, activeNamespace);
}

function renderNamespaceSubgraph(namespace) {
  const subgraph = (currentGraph.subgraphs || []).find((candidate) => candidate.id === namespace);
  if (!subgraph) return;
  currentViewNamespace = namespace;
  stateGraphHeading.textContent = `States in namespace “${namespace}”`;
  stateGraphBack.classList.remove('hidden');
  const selectedState = activeNamespace === namespace ? activeState : undefined;
  renderCytoscape(subgraph.states, subgraph.edges, false, selectedState);
}

function renderCytoscape(nodes, edges, namespaceOverview, activeNodeID) {
  clearSelectedEdge();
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
  const expandableNamespaces = new Set(
    namespaceOverview
      ? (currentGraph && currentGraph.subgraphs || [])
        .filter((subgraph) => subgraph.states && subgraph.states.length > 1)
        .map((subgraph) => subgraph.id)
      : [],
  );
  stateGraphInstance = cytoscape({
    container: stateGraph,
    elements: [
      ...nodes.map((state) => ({
        classes: namespaceOverview && !expandableNamespaces.has(state.id) ? 'non-interactive-namespace' : '',
        data: {
          id: state.id,
          label: state.id,
          ...(state.terminating ? { terminating: true } : {}),
        },
      })),
      ...edges.map((edge, index) => ({
        classes: edge.from === edge.to ? 'self-loop' : '',
        data: { id: `transition-${index}`, source: edge.from, target: edge.to, transitions: edge.transitions || [] },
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
        selector: 'node.non-interactive-namespace',
        style: {
          'background-color': '#18233a',
          'border-color': '#7185a5',
          color: '#aebbd0',
        },
      },
      {
        selector: 'node.non-interactive-namespace[terminating]',
        style: {
          'background-color': '#285248',
          'border-color': '#61d4b3',
          color: '#dffbef',
        },
      },
      {
        selector: 'node.active',
        style: {
          'background-color': '#f6c85f',
          'border-color': '#fff1b8',
          'border-width': 4,
          color: '#201900',
        },
      },
      {
        selector: 'edge',
        style: {
          'curve-style': 'bezier',
          'line-color': '#7185a5',
          'target-arrow-color': '#7185a5',
          'target-arrow-shape': 'triangle',
          width: 2,
        },
      },
      {
        selector: 'edge.selected-transition',
        style: {
          'line-color': '#f6c85f',
          'target-arrow-color': '#f6c85f',
          width: 3,
          'z-index': 9999,
        },
      },
      {
        selector: 'edge.self-loop',
        style: {
          'curve-style': 'bezier',
          'loop-direction': '-90deg',
          'loop-sweep': '90deg',
        },
      },
      {
        selector: ':selected',
        style: { 'overlay-color': '#61d4b3', 'overlay-opacity': 0.18 },
      },
    ],
  });

  if (activeNodeID) colorActiveNode(activeNodeID);
  stateGraphInstance.on('tap', 'edge', (event) => {
    clearSelectedEdge();
    event.target.addClass('selected-transition');
    stateGraphTransitionList.replaceChildren(...event.target.data('transitions').map((transition) => {
      const item = document.createElement('li');
      item.textContent = transition;
      return item;
    }));
    stateGraphTransitions.classList.remove('hidden');
  });
  stateGraphInstance.on('tap', (event) => {
    if (event.target === stateGraphInstance) {
      clearSelectedEdge();
    }
  });
  if (namespaceOverview) {
    stateGraphInstance.on('tap', 'node', (event) => {
      const namespace = event.target.id();
      if (expandableNamespaces.has(namespace)) renderNamespaceSubgraph(namespace);
    });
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

function clearSelectedEdge() {
  if (stateGraphInstance) stateGraphInstance.edges().removeClass('selected-transition');
  stateGraphTransitionList.replaceChildren();
  stateGraphTransitions.classList.add('hidden');
}

function colorActiveNode(nodeID) {
  if (!stateGraphInstance) return;
  stateGraphInstance.nodes().removeClass('active');
  if (nodeID) stateGraphInstance.getElementById(nodeID).addClass('active');
}

stateGraphBack.addEventListener('click', renderNamespaceGraph);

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

function graphLabel(label) {
  return Array.from(label).map((character, index) =>
    `${character}${(index + 1) % 18 === 0 ? '\u200b' : ''}`,
  ).join('');
}

function graphNodeDimensions(label, namespaceOverview) {
  const minimumWidth = namespaceOverview ? 100 : 80;
  const maximumWidth = namespaceOverview ? 220 : 190;
  const horizontalPadding = 24;
  const characterWidth = 7.2;
  const width = Math.min(
    maximumWidth,
    Math.max(minimumWidth, label.length * characterWidth + horizontalPadding),
  );
  const charactersPerLine = Math.max(1, Math.floor((width - horizontalPadding) / characterWidth));
  const lines = Math.ceil(label.length / charactersPerLine);
  const minimumHeight = namespaceOverview ? 55 : 45;
  const height = Math.max(minimumHeight, lines * 16 + 20);
  return { width, height, textMaxWidth: width - horizontalPadding };
}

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
      ...nodes.map((state) => {
        const dimensions = graphNodeDimensions(state.id, namespaceOverview);
        return {
          classes: namespaceOverview && !expandableNamespaces.has(state.id) ? 'non-interactive-namespace' : '',
          data: {
            id: state.id,
            label: graphLabel(state.id),
            nodeHeight: dimensions.height,
            nodeWidth: dimensions.width,
            textMaxWidth: dimensions.textMaxWidth,
            ...(state.terminating ? { terminating: true } : {}),
          },
        };
      }),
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
          'text-max-width': 'data(textMaxWidth)',
          width: 'data(nodeWidth)',
          height: 'data(nodeHeight)',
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
          'loop-sweep': '-120deg',
          'z-index': 10,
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
    padding: 70,
    idealEdgeLength: namespaceOverview ? 240 : 190,
    nodeRepulsion: 18000,
    nodeOverlap: 30,
    componentSpacing: 160,
    gravity: 0.1,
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

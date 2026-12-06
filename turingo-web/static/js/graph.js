const stateGraph = document.querySelector('#state-graph');

function renderGraph(graph) {
  if (!graph || !graph.states || !graph.states.length) {
    stateGraph.innerHTML = '<p>No program states to display.</p>';
    return;
  }

  const width = 960;
  const height = Math.max(360, Math.ceil(graph.states.length / 5) * 150);
  const centerX = width / 2;
  const centerY = height / 2;
  const radius = Math.max(100, Math.min(width * 0.38, height * 0.38));
  const positions = new Map();
  graph.states.forEach((state, index) => {
    const angle = -Math.PI / 2 + (index * 2 * Math.PI) / graph.states.length;
    positions.set(state.id, {
      x: centerX + radius * Math.cos(angle),
      y: centerY + radius * Math.sin(angle),
    });
  });

  const edges = graph.edges.map((edge, index) => {
    const from = positions.get(edge.from);
    const to = positions.get(edge.to);
    if (!from || !to) return '';
    let path;
    let labelX;
    let labelY;
    if (edge.from === edge.to) {
      path = `M ${from.x} ${from.y - 28} C ${from.x - 55} ${from.y - 100}, ${from.x + 55} ${from.y - 100}, ${from.x} ${from.y - 28}`;
      labelX = from.x;
      labelY = from.y - 92;
    } else {
      const dx = to.x - from.x;
      const dy = to.y - from.y;
      const length = Math.hypot(dx, dy) || 1;
      const offset = (index % 3 - 1) * 18;
      const normalX = -dy / length;
      const normalY = dx / length;
      const startX = from.x + normalX * offset;
      const startY = from.y + normalY * offset;
      const endX = to.x + normalX * offset;
      const endY = to.y + normalY * offset;
      path = `M ${startX} ${startY} L ${endX} ${endY}`;
      labelX = (startX + endX) / 2 + normalX * 12;
      labelY = (startY + endY) / 2 + normalY * 12;
    }
    return `<path class="state-graph-edge" d="${path}" marker-end="url(#state-graph-arrow)"><title>${escapeHTML(edge.label)}</title></path><text class="state-graph-edge-label" x="${labelX}" y="${labelY}">${escapeHTML(edge.label)}</text>`;
  }).join('');

  const vertices = graph.states.map((state) => {
    const position = positions.get(state.id);
    const terminating = state.terminating ? ' terminating' : '';
    return `<g class="state-graph-vertex${terminating}" transform="translate(${position.x} ${position.y})"><title>${escapeHTML(state.id)}</title><circle r="30"></circle><text text-anchor="middle" dy=".35em">${escapeHTML(state.id)}</text></g>`;
  }).join('');

  stateGraph.innerHTML = `<svg class="state-graph" viewBox="0 0 ${width} ${height}" role="img" aria-label="Directed graph of program states"><defs><marker id="state-graph-arrow" markerWidth="10" markerHeight="10" refX="8" refY="4" orient="auto"><path d="M 0 0 L 8 4 L 0 8 z"></path></marker></defs>${edges}${vertices}</svg>`;
}

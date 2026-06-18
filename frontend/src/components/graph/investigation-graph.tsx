"use client";

import { useEffect, useRef } from "react";
import cytoscape, { Core } from "cytoscape";

interface Props {
  target: string;
  graphData?: { nodes?: Array<{ id?: string; label?: string }>; edges?: Array<{ source?: string; target?: string }> };
}

/**
 * Cytoscape.js investigation graph — §4 Web Dashboard
 */
export function InvestigationGraph({ target, graphData }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const cyRef = useRef<Core | null>(null);

  useEffect(() => {
    if (!containerRef.current) return;

    const cy = cytoscape({
      container: containerRef.current,
      style: [
        {
          selector: "node",
          style: {
            label: "data(label)",
            "background-color": "#0ea5e9",
            color: "#e2e8f0",
            "font-size": "10px",
          },
        },
        {
          selector: "edge",
          style: {
            width: 2,
            "line-color": "#334155",
            "target-arrow-color": "#334155",
            "target-arrow-shape": "triangle",
            "curve-style": "bezier",
          },
        },
      ],
      layout: { name: "cose", animate: true },
    });

    const elements: cytoscape.ElementDefinition[] = [];
    if (graphData?.nodes?.length) {
      for (const n of graphData.nodes) {
        elements.push({ group: "nodes", data: { id: n.id ?? n.label, label: n.label ?? n.id } });
      }
      for (const e of graphData.edges ?? []) {
        elements.push({ group: "edges", data: { id: `${e.source}-${e.target}`, source: e.source, target: e.target } });
      }
    } else {
      elements.push(
        { group: "nodes", data: { id: "target", label: target } },
        { group: "nodes", data: { id: "email", label: "email" } },
        { group: "nodes", data: { id: "social", label: "social" } },
        { group: "edges", data: { id: "e1", source: "target", target: "email" } },
        { group: "edges", data: { id: "e2", source: "target", target: "social" } },
      );
    }
    cy.add(elements);
    cy.layout({ name: "cose" }).run();

    cyRef.current = cy;
    return () => {
      cy.destroy();
      cyRef.current = null;
    };
  }, [target, graphData]);

  return (
    <div className="h-full min-h-[500px] rounded-lg border border-[hsl(var(--border))] bg-[hsl(var(--card))]">
      <div ref={containerRef} className="w-full h-[500px]" />
    </div>
  );
}

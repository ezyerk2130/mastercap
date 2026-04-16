"use client";

import { useCallback, useMemo } from "react";
import {
  ReactFlow,
  Background,
  Controls,
  type Node,
  type Edge,
  type NodeTypes,
  Position,
  Handle,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { cn } from "@/lib/utils";
import type { Director, BoardCommittee, Shareholder } from "@/types/api";

// ---------- Custom Nodes ----------

interface ShareholderNodeData {
  label: string;
  type: string;
  isUbo: boolean;
  [key: string]: unknown;
}

function ShareholderNode({
  data,
  selected,
}: {
  data: ShareholderNodeData;
  selected?: boolean;
}) {
  return (
    <div
      className={cn(
        "rounded-lg border-2 bg-blue-50 px-4 py-3 text-center shadow-sm min-w-[140px]",
        selected ? "border-blue-500 ring-2 ring-blue-200" : "border-blue-200"
      )}
    >
      <Handle type="source" position={Position.Bottom} className="!bg-blue-400" />
      <div className="text-xs font-medium uppercase text-blue-500 mb-1">
        {data.type}
      </div>
      <div className="text-sm font-semibold text-gray-900">{data.label}</div>
      {data.isUbo && (
        <span className="mt-1 inline-block rounded-full bg-blue-100 px-2 py-0.5 text-[10px] font-medium text-blue-700">
          UBO
        </span>
      )}
    </div>
  );
}

interface DirectorNodeData {
  label: string;
  directorType: string;
  isChairman: boolean;
  [key: string]: unknown;
}

function DirectorNode({
  data,
  selected,
}: {
  data: DirectorNodeData;
  selected?: boolean;
}) {
  return (
    <div
      className={cn(
        "rounded-lg border-2 bg-emerald-50 px-4 py-3 text-center shadow-sm min-w-[140px]",
        selected
          ? "border-emerald-500 ring-2 ring-emerald-200"
          : "border-emerald-200"
      )}
    >
      <Handle type="target" position={Position.Top} className="!bg-emerald-400" />
      <Handle type="source" position={Position.Bottom} className="!bg-emerald-400" />
      <div className="text-xs font-medium uppercase text-emerald-600 mb-1">
        {data.directorType}
      </div>
      <div className="text-sm font-semibold text-gray-900">{data.label}</div>
      {data.isChairman && (
        <span className="mt-1 inline-block rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-medium text-emerald-700">
          Chairman
        </span>
      )}
    </div>
  );
}

interface CommitteeNodeData {
  label: string;
  memberCount: number;
  [key: string]: unknown;
}

function CommitteeNode({
  data,
  selected,
}: {
  data: CommitteeNodeData;
  selected?: boolean;
}) {
  return (
    <div
      className={cn(
        "rounded-lg border-2 bg-purple-50 px-4 py-3 text-center shadow-sm min-w-[140px]",
        selected
          ? "border-purple-500 ring-2 ring-purple-200"
          : "border-purple-200"
      )}
    >
      <Handle type="target" position={Position.Top} className="!bg-purple-400" />
      <div className="text-xs font-medium uppercase text-purple-600 mb-1">
        Committee
      </div>
      <div className="text-sm font-semibold text-gray-900">{data.label}</div>
      <div className="text-xs text-gray-500 mt-1">
        {data.memberCount} members
      </div>
    </div>
  );
}

const nodeTypes: NodeTypes = {
  shareholder: ShareholderNode,
  director: DirectorNode,
  committee: CommitteeNode,
} as unknown as NodeTypes;

// ---------- Main Component ----------

export interface GovernanceTreeData {
  shareholders: Shareholder[];
  directors: Director[];
  committees: BoardCommittee[];
}

interface GovernanceTreeProps {
  data: GovernanceTreeData;
  onNodeClick: (nodeType: string, entityId: string) => void;
  className?: string;
}

export function GovernanceTree({
  data,
  onNodeClick,
  className,
}: GovernanceTreeProps) {
  const { nodes, edges } = useMemo(() => {
    const n: Node[] = [];
    const e: Edge[] = [];

    const shareholderSpacing = 180;
    const shareholderStartX =
      -(data.shareholders.length - 1) * (shareholderSpacing / 2);

    data.shareholders.forEach((sh, i) => {
      n.push({
        id: `sh-${sh.id}`,
        type: "shareholder",
        position: { x: shareholderStartX + i * shareholderSpacing, y: 0 },
        data: {
          label: sh.full_name,
          type: sh.shareholder_type,
          isUbo: sh.is_ubo,
        },
      });
    });

    const directorSpacing = 180;
    const directorStartX =
      -(data.directors.length - 1) * (directorSpacing / 2);

    data.directors.forEach((dir, i) => {
      n.push({
        id: `dir-${dir.id}`,
        type: "director",
        position: { x: directorStartX + i * directorSpacing, y: 200 },
        data: {
          label: dir.full_name,
          directorType: dir.director_type,
          isChairman: dir.is_chairman,
        },
      });

      // Connect all shareholders to all directors (board elected by shareholders)
      data.shareholders.forEach((sh) => {
        e.push({
          id: `e-sh-${sh.id}-dir-${dir.id}`,
          source: `sh-${sh.id}`,
          target: `dir-${dir.id}`,
          style: { stroke: "#94a3b8", strokeWidth: 1 },
          animated: false,
        });
      });
    });

    const committeeSpacing = 220;
    const committeeStartX =
      -(data.committees.length - 1) * (committeeSpacing / 2);

    data.committees.forEach((comm, i) => {
      n.push({
        id: `comm-${comm.id}`,
        type: "committee",
        position: { x: committeeStartX + i * committeeSpacing, y: 400 },
        data: {
          label: comm.name,
          memberCount: comm.members.length,
        },
      });

      // Connect committee to its member directors
      comm.members.forEach((member) => {
        e.push({
          id: `e-dir-${member.director_id}-comm-${comm.id}`,
          source: `dir-${member.director_id}`,
          target: `comm-${comm.id}`,
          style: { stroke: "#a78bfa", strokeWidth: 1.5 },
          animated: false,
        });
      });
    });

    return { nodes: n, edges: e };
  }, [data]);

  const handleNodeClick = useCallback(
    (_event: React.MouseEvent, node: Node) => {
      const [type, ...idParts] = node.id.split("-");
      const entityId = idParts.join("-");
      const typeMap: Record<string, string> = {
        sh: "shareholder",
        dir: "director",
        comm: "committee",
      };
      onNodeClick(typeMap[type] || type, entityId);
    },
    [onNodeClick]
  );

  return (
    <div className={cn("h-[500px] w-full rounded-lg border bg-white", className)}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        onNodeClick={handleNodeClick}
        fitView
        fitViewOptions={{ padding: 0.3 }}
        proOptions={{ hideAttribution: true }}
        nodesDraggable={false}
        nodesConnectable={false}
        elementsSelectable
        minZoom={0.3}
        maxZoom={1.5}
      >
        <Background />
        <Controls showInteractive={false} />
      </ReactFlow>
    </div>
  );
}

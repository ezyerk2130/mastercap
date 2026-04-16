"use client";

import {
  ResponsiveContainer,
  Treemap,
  Tooltip,
} from "recharts";
import { cn } from "@/lib/utils";
import type { ComplianceItem } from "@/types/api";

interface ComplianceHeatmapProps {
  items: ComplianceItem[];
  className?: string;
}

interface HeatmapEntry {
  name: string;
  size: number;
  color: string;
  status: string;
}

const STATUS_COLOR_MAP: Record<string, string> = {
  submitted: "#22c55e",
  pending: "#f59e0b",
  overdue: "#ef4444",
  waived: "#9ca3af",
};

function CustomContent(props: {
  x?: number;
  y?: number;
  width?: number;
  height?: number;
  name?: string;
  color?: string;
}) {
  const { x = 0, y = 0, width = 0, height = 0, name, color } = props;

  if (width < 40 || height < 25) return null;

  return (
    <g>
      <rect
        x={x}
        y={y}
        width={width}
        height={height}
        fill={color || "#e5e7eb"}
        stroke="#fff"
        strokeWidth={2}
        rx={4}
      />
      <text
        x={x + width / 2}
        y={y + height / 2}
        textAnchor="middle"
        dominantBaseline="central"
        fill="#fff"
        fontSize={11}
        fontWeight={600}
      >
        {name && name.length > width / 7 ? name.slice(0, Math.floor(width / 7)) + "..." : name}
      </text>
    </g>
  );
}

export function ComplianceHeatmap({ items, className }: ComplianceHeatmapProps) {
  const data: HeatmapEntry[] = items.map((item) => ({
    name: item.item_type.replace(/_/g, " "),
    size: 1,
    color: STATUS_COLOR_MAP[item.status] || "#9ca3af",
    status: item.status,
  }));

  if (data.length === 0) {
    return null;
  }

  return (
    <div className={cn("rounded-lg border bg-white p-6 shadow-sm", className)}>
      <div className="mb-4 flex items-center justify-between">
        <h3 className="text-lg font-semibold text-gray-900">Compliance Status</h3>
        <div className="flex items-center gap-3 text-xs">
          <span className="flex items-center gap-1">
            <span className="inline-block h-2.5 w-2.5 rounded-full bg-green-500" /> Submitted
          </span>
          <span className="flex items-center gap-1">
            <span className="inline-block h-2.5 w-2.5 rounded-full bg-yellow-500" /> Pending
          </span>
          <span className="flex items-center gap-1">
            <span className="inline-block h-2.5 w-2.5 rounded-full bg-red-500" /> Overdue
          </span>
        </div>
      </div>
      <ResponsiveContainer width="100%" height={200}>
        <Treemap
          data={data}
          dataKey="size"
          aspectRatio={4 / 3}
          content={<CustomContent />}
        >
          <Tooltip
            formatter={(_value: unknown, _name: string, props: { payload?: HeatmapEntry }) =>
              [props.payload?.status || "", props.payload?.name || ""]
            }
          />
        </Treemap>
      </ResponsiveContainer>
    </div>
  );
}

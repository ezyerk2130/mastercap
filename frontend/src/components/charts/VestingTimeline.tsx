"use client";

import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  Cell,
} from "recharts";
import { useTranslations } from "next-intl";
import type { ESOPGrant } from "@/types/api";
import { cn } from "@/lib/utils";

interface VestingTimelineProps {
  grants: ESOPGrant[];
  className?: string;
}

interface ChartData {
  name: string;
  cliff: number;
  vesting: number;
  totalOptions: number;
  status: string;
}

const STATUS_COLORS: Record<string, string> = {
  active: "#22c55e",
  exercised: "#3b82f6",
  cancelled: "#ef4444",
  expired: "#9ca3af",
};

export function VestingTimeline({ grants, className }: VestingTimelineProps) {
  const t = useTranslations("esop");

  const chartData: ChartData[] = grants.map((grant) => ({
    name: grant.employee_name || grant.employee_id.slice(0, 8),
    cliff: grant.cliff_months,
    vesting: grant.vesting_months - grant.cliff_months,
    totalOptions: Number(grant.total_options),
    status: grant.status,
  }));

  if (chartData.length === 0) {
    return null;
  }

  return (
    <div className={cn("rounded-lg border bg-white p-6 shadow-sm", className)}>
      <h3 className="mb-4 text-lg font-semibold text-gray-900">
        {t("vestingTimeline")}
      </h3>
      <ResponsiveContainer width="100%" height={Math.max(200, grants.length * 50 + 60)}>
        <BarChart
          data={chartData}
          layout="vertical"
          margin={{ top: 5, right: 30, left: 100, bottom: 5 }}
          barCategoryGap="20%"
        >
          <CartesianGrid strokeDasharray="3 3" horizontal={false} />
          <XAxis
            type="number"
            label={{ value: "Months", position: "insideBottom", offset: -5 }}
          />
          <YAxis type="category" dataKey="name" width={90} tick={{ fontSize: 12 }} />
          <Tooltip
            formatter={(value: number, name: string) => [
              `${value} months`,
              name === "cliff" ? t("cliff") : t("vesting"),
            ]}
            labelFormatter={(label: string) => label}
          />
          <Legend
            formatter={(value: string) =>
              value === "cliff" ? t("cliff") : t("vesting")
            }
          />
          <Bar dataKey="cliff" stackId="a" fill="#f59e0b" radius={[0, 0, 0, 0]}>
            {chartData.map((entry, index) => (
              <Cell
                key={`cliff-${index}`}
                fill="#f59e0b"
                opacity={entry.status === "active" ? 1 : 0.5}
              />
            ))}
          </Bar>
          <Bar dataKey="vesting" stackId="a" fill="#22c55e" radius={[0, 4, 4, 0]}>
            {chartData.map((entry, index) => (
              <Cell
                key={`vest-${index}`}
                fill={STATUS_COLORS[entry.status] || "#22c55e"}
                opacity={entry.status === "active" ? 1 : 0.5}
              />
            ))}
          </Bar>
        </BarChart>
      </ResponsiveContainer>
    </div>
  );
}

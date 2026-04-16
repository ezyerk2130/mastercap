"use client";

import { useMemo, useState } from "react";
import { useTranslations } from "next-intl";
import { PieChart, Pie, Cell, Tooltip, ResponsiveContainer, Legend } from "recharts";
import { formatNumber } from "@/lib/utils";
import { CurrencyDisplay } from "@/components/shared/CurrencyDisplay";
import type { CapTableEntry } from "@/types/api";

// ---------- Types ----------

interface DilutionModelerProps {
  entries: CapTableEntry[];
  className?: string;
}

interface OwnershipRow {
  name: string;
  sharesBefore: number;
  pctBefore: number;
  sharesAfter: number;
  pctAfter: number;
  dilution: number;
}

interface ChartSegment {
  name: string;
  value: number;
}

// ---------- Colors ----------

const COLORS = [
  "#2563eb", "#7c3aed", "#db2777", "#ea580c", "#d97706",
  "#65a30d", "#0d9488", "#0284c7", "#6366f1", "#e11d48",
];

const NEW_INVESTOR_COLOR = "#10b981";

// ---------- Component ----------

export function DilutionModeler({ entries, className = "" }: DilutionModelerProps) {
  const t = useTranslations("capTable");

  const [preMoneyValuation, setPreMoneyValuation] = useState<string>("");
  const [investmentAmount, setInvestmentAmount] = useState<string>("");
  const [newSharePriceOverride, setNewSharePriceOverride] = useState<string>("");

  // Aggregate shares by shareholder
  const shareholders = useMemo(() => {
    const map = new Map<string, { name: string; shares: number }>();
    for (const entry of entries) {
      const existing = map.get(entry.shareholder_id);
      const shares = Number(entry.total_shares);
      if (existing) {
        existing.shares += shares;
      } else {
        map.set(entry.shareholder_id, { name: entry.full_name, shares });
      }
    }
    return Array.from(map.values()).sort((a, b) => b.shares - a.shares);
  }, [entries]);

  const totalSharesBefore = useMemo(
    () => shareholders.reduce((sum, s) => sum + s.shares, 0),
    [shareholders]
  );

  // Derived calculations
  const preMoney = Number(preMoneyValuation) || 0;
  const investment = Number(investmentAmount) || 0;
  const postMoneyValuation = preMoney + investment;

  const impliedSharePrice =
    totalSharesBefore > 0 && preMoney > 0
      ? preMoney / totalSharesBefore
      : 0;

  const effectiveSharePrice = Number(newSharePriceOverride) || impliedSharePrice;

  const newSharesIssued =
    effectiveSharePrice > 0 ? Math.round(investment / effectiveSharePrice) : 0;

  const totalSharesAfter = totalSharesBefore + newSharesIssued;

  // Build comparison table data
  const comparisonRows: OwnershipRow[] = useMemo(() => {
    if (totalSharesBefore === 0 || investment === 0 || effectiveSharePrice === 0) {
      return [];
    }

    return shareholders.map((s) => {
      const pctBefore =
        totalSharesBefore > 0 ? (s.shares / totalSharesBefore) * 100 : 0;
      const pctAfter =
        totalSharesAfter > 0 ? (s.shares / totalSharesAfter) * 100 : 0;
      const dilution = pctBefore > 0 ? ((pctBefore - pctAfter) / pctBefore) * 100 : 0;

      return {
        name: s.name,
        sharesBefore: s.shares,
        pctBefore,
        sharesAfter: s.shares,
        pctAfter,
        dilution,
      };
    });
  }, [shareholders, totalSharesBefore, totalSharesAfter, investment, effectiveSharePrice]);

  // Chart data
  const beforeChartData: ChartSegment[] = useMemo(
    () => shareholders.map((s) => ({ name: s.name, value: s.shares })),
    [shareholders]
  );

  const afterChartData: ChartSegment[] = useMemo(() => {
    if (newSharesIssued === 0) return beforeChartData;
    return [
      ...shareholders.map((s) => ({ name: s.name, value: s.shares })),
      { name: t("dilutionNewInvestor"), value: newSharesIssued },
    ];
  }, [shareholders, newSharesIssued, beforeChartData, t]);

  const hasValidInput = preMoney > 0 && investment > 0 && totalSharesBefore > 0;

  const labelClass = "block text-sm font-medium text-gray-700 mb-1";
  const inputClass =
    "w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500";

  return (
    <div className={`rounded-lg border bg-white p-6 shadow-sm ${className}`}>
      <h2 className="text-lg font-semibold text-gray-900 mb-6">
        {t("dilutionScenarioModeler")}
      </h2>

      {/* Inputs */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3 mb-6">
        <div>
          <label htmlFor="dm-premoney" className={labelClass}>
            {t("dilutionPreMoney")}
          </label>
          <input
            id="dm-premoney"
            type="number"
            min="0"
            step="1000"
            value={preMoneyValuation}
            onChange={(e) => setPreMoneyValuation(e.target.value)}
            placeholder="e.g. 5000000"
            className={inputClass}
            aria-describedby="dm-premoney-desc"
          />
          <p id="dm-premoney-desc" className="mt-1 text-xs text-gray-500">
            USD
          </p>
        </div>
        <div>
          <label htmlFor="dm-investment" className={labelClass}>
            {t("dilutionInvestment")}
          </label>
          <input
            id="dm-investment"
            type="number"
            min="0"
            step="1000"
            value={investmentAmount}
            onChange={(e) => setInvestmentAmount(e.target.value)}
            placeholder="e.g. 1000000"
            className={inputClass}
            aria-describedby="dm-investment-desc"
          />
          <p id="dm-investment-desc" className="mt-1 text-xs text-gray-500">
            USD
          </p>
        </div>
        <div>
          <label htmlFor="dm-shareprice" className={labelClass}>
            {t("dilutionSharePrice")}
          </label>
          <input
            id="dm-shareprice"
            type="number"
            min="0"
            step="0.01"
            value={newSharePriceOverride}
            onChange={(e) => setNewSharePriceOverride(e.target.value)}
            placeholder={
              impliedSharePrice > 0
                ? `${t("dilutionImplied")}: $${impliedSharePrice.toFixed(2)}`
                : "USD"
            }
            className={inputClass}
            aria-describedby="dm-shareprice-desc"
          />
          <p id="dm-shareprice-desc" className="mt-1 text-xs text-gray-500">
            {t("dilutionSharePriceHint")}
          </p>
        </div>
      </div>

      {/* Computed summary */}
      {hasValidInput && (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4 mb-6">
          <div className="rounded-lg bg-gray-50 p-3">
            <p className="text-xs text-gray-500">{t("dilutionPostMoney")}</p>
            <p className="mt-1 text-sm font-semibold">
              <CurrencyDisplay amountUSD={postMoneyValuation} showBoth={false} />
            </p>
          </div>
          <div className="rounded-lg bg-gray-50 p-3">
            <p className="text-xs text-gray-500">{t("dilutionNewShares")}</p>
            <p className="mt-1 text-sm font-semibold">{formatNumber(newSharesIssued)}</p>
          </div>
          <div className="rounded-lg bg-gray-50 p-3">
            <p className="text-xs text-gray-500">{t("dilutionEffectivePrice")}</p>
            <p className="mt-1 text-sm font-semibold">
              <CurrencyDisplay amountUSD={effectiveSharePrice} showBoth={false} />
            </p>
          </div>
          <div className="rounded-lg bg-gray-50 p-3">
            <p className="text-xs text-gray-500">{t("dilutionTotalSharesAfter")}</p>
            <p className="mt-1 text-sm font-semibold">{formatNumber(totalSharesAfter)}</p>
          </div>
        </div>
      )}

      {/* Side-by-side donut charts */}
      {hasValidInput && newSharesIssued > 0 && (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-2 mb-6">
          <div>
            <h3 className="mb-2 text-sm font-medium text-gray-700 text-center">
              {t("dilutionBefore")}
            </h3>
            <ResponsiveContainer width="100%" height={280}>
              <PieChart>
                <Pie
                  data={beforeChartData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  dataKey="value"
                  nameKey="name"
                  paddingAngle={2}
                >
                  {beforeChartData.map((_, index) => (
                    <Cell
                      key={`before-${index}`}
                      fill={COLORS[index % COLORS.length]}
                    />
                  ))}
                </Pie>
                <Tooltip
                  formatter={(value: number) => formatNumber(value)}
                />
                <Legend
                  verticalAlign="bottom"
                  height={36}
                  formatter={(value: string) =>
                    value.length > 18 ? `${value.slice(0, 18)}...` : value
                  }
                />
              </PieChart>
            </ResponsiveContainer>
          </div>
          <div>
            <h3 className="mb-2 text-sm font-medium text-gray-700 text-center">
              {t("dilutionAfter")}
            </h3>
            <ResponsiveContainer width="100%" height={280}>
              <PieChart>
                <Pie
                  data={afterChartData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  dataKey="value"
                  nameKey="name"
                  paddingAngle={2}
                >
                  {afterChartData.map((entry, index) => (
                    <Cell
                      key={`after-${index}`}
                      fill={
                        entry.name === t("dilutionNewInvestor")
                          ? NEW_INVESTOR_COLOR
                          : COLORS[index % COLORS.length]
                      }
                    />
                  ))}
                </Pie>
                <Tooltip
                  formatter={(value: number) => formatNumber(value)}
                />
                <Legend
                  verticalAlign="bottom"
                  height={36}
                  formatter={(value: string) =>
                    value.length > 18 ? `${value.slice(0, 18)}...` : value
                  }
                />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>
      )}

      {/* Comparison table */}
      {comparisonRows.length > 0 && (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b bg-gray-50">
                <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("shareholder")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("dilutionSharesBefore")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("dilutionPctBefore")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("dilutionPctAfter")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("dilutionPctDilution")}
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {comparisonRows.map((row) => (
                <tr key={row.name} className="hover:bg-gray-50 transition-colors">
                  <td className="px-4 py-3 font-medium text-gray-900">
                    {row.name}
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {formatNumber(row.sharesBefore)}
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {row.pctBefore.toFixed(2)}%
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {row.pctAfter.toFixed(2)}%
                  </td>
                  <td className="px-4 py-3 text-right font-mono text-red-600">
                    -{row.dilution.toFixed(2)}%
                  </td>
                </tr>
              ))}
              {/* New investor row */}
              <tr className="bg-green-50 font-medium">
                <td className="px-4 py-3 text-green-800">
                  {t("dilutionNewInvestor")}
                </td>
                <td className="px-4 py-3 text-right font-mono text-green-800">
                  —
                </td>
                <td className="px-4 py-3 text-right font-mono text-green-800">
                  0.00%
                </td>
                <td className="px-4 py-3 text-right font-mono text-green-800">
                  {totalSharesAfter > 0
                    ? ((newSharesIssued / totalSharesAfter) * 100).toFixed(2)
                    : "0.00"}
                  %
                </td>
                <td className="px-4 py-3 text-right font-mono text-green-800">
                  —
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      )}

      {/* Empty state */}
      {!hasValidInput && totalSharesBefore > 0 && (
        <p className="text-center text-sm text-gray-500 py-4">
          {t("dilutionEnterValues")}
        </p>
      )}

      {totalSharesBefore === 0 && (
        <p className="text-center text-sm text-gray-500 py-4">
          {t("noShareholders")}
        </p>
      )}
    </div>
  );
}

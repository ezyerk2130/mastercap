"use client";

import { useMemo } from "react";
import { useTranslations } from "next-intl";
import { formatCurrencyUSD, formatCurrencyTZS, formatNumber } from "@/lib/utils";
import { useExchangeRate } from "@/hooks/useExchangeRate";
import type { ESOPGrant } from "@/types/api";

// ---------- Types ----------

interface EmployeeWealthProps {
  grants: ESOPGrant[];
  currentSharePrice: number;
  className?: string;
}

interface GrantValue {
  employeeName: string;
  totalOptions: number;
  vestedOptions: number;
  exercisePrice: number;
  currentPrice: number;
  spreadPerOption: number;
  currentValueUSD: number;
  currentValueTZS: number;
}

// ---------- Helpers ----------

function computeVestedOptions(grant: ESOPGrant): number {
  const grantDate = new Date(grant.grant_date);
  const now = new Date();
  const monthsElapsed =
    (now.getFullYear() - grantDate.getFullYear()) * 12 +
    (now.getMonth() - grantDate.getMonth());

  if (monthsElapsed < grant.cliff_months) {
    return 0;
  }

  const total = Number(grant.total_options);
  const vestingMonths = grant.vesting_months;

  if (vestingMonths <= 0) return total;

  const vestedRatio = Math.min(monthsElapsed / vestingMonths, 1);
  return Math.floor(total * vestedRatio);
}

// ---------- Component ----------

export function EmployeeWealth({
  grants,
  currentSharePrice,
  className = "",
}: EmployeeWealthProps) {
  const t = useTranslations("esop");
  const { rate: exchangeRate, isLoading: rateLoading } = useExchangeRate();

  const grantValues: GrantValue[] = useMemo(() => {
    return grants
      .filter((g) => g.status === "active")
      .map((grant) => {
        const totalOptions = Number(grant.total_options);
        const vestedOptions = computeVestedOptions(grant);
        const exercisePrice = Number(grant.exercise_price);
        const spreadPerOption = Math.max(currentSharePrice - exercisePrice, 0);
        const currentValueUSD = vestedOptions * spreadPerOption;
        const currentValueTZS = currentValueUSD * exchangeRate;

        return {
          employeeName: grant.employee_name ?? grant.employee_id.slice(0, 8),
          totalOptions,
          vestedOptions,
          exercisePrice,
          currentPrice: currentSharePrice,
          spreadPerOption,
          currentValueUSD,
          currentValueTZS,
        };
      });
  }, [grants, currentSharePrice, exchangeRate]);

  const totalValueUSD = useMemo(
    () => grantValues.reduce((sum, g) => sum + g.currentValueUSD, 0),
    [grantValues]
  );

  const totalValueTZS = totalValueUSD * exchangeRate;

  if (grants.length === 0) {
    return null;
  }

  return (
    <div className={`rounded-lg border bg-white p-6 shadow-sm ${className}`}>
      <h2 className="text-lg font-semibold text-gray-900 mb-4">
        {t("wealthTitle")}
      </h2>

      {/* Summary card */}
      <div className="mb-6 rounded-lg bg-gradient-to-r from-brand-50 to-green-50 p-4">
        <p className="text-sm text-gray-600">{t("wealthTotalValue")}</p>
        <div className="mt-1 flex flex-wrap items-baseline gap-3">
          <span className="text-2xl font-bold text-gray-900">
            {formatCurrencyUSD(totalValueUSD)}
          </span>
          <span className="text-sm text-gray-500">
            ({rateLoading ? "..." : formatCurrencyTZS(totalValueTZS)})
          </span>
        </div>
        <p className="mt-1 text-xs text-gray-500">
          {t("wealthBasedOn", { price: currentSharePrice.toFixed(2) })}
        </p>
      </div>

      {/* Per-grant breakdown table */}
      {grantValues.length > 0 ? (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b bg-gray-50">
                <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("employee")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("wealthVestedOptions")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("exercisePrice")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("wealthSpread")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("wealthValueUSD")}
                </th>
                <th className="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">
                  {t("wealthValueTZS")}
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {grantValues.map((gv, idx) => (
                <tr key={idx} className="hover:bg-gray-50 transition-colors">
                  <td className="px-4 py-3 font-medium text-gray-900">
                    {gv.employeeName}
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {formatNumber(gv.vestedOptions)}{" "}
                    <span className="text-gray-400">
                      / {formatNumber(gv.totalOptions)}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {formatCurrencyUSD(gv.exercisePrice)}
                  </td>
                  <td className="px-4 py-3 text-right font-mono">
                    {formatCurrencyUSD(gv.spreadPerOption)}
                  </td>
                  <td className="px-4 py-3 text-right font-mono font-medium text-green-700">
                    {formatCurrencyUSD(gv.currentValueUSD)}
                  </td>
                  <td className="px-4 py-3 text-right font-mono text-gray-600">
                    {formatCurrencyTZS(gv.currentValueTZS)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p className="text-sm text-gray-500 text-center py-4">
          {t("wealthNoVested")}
        </p>
      )}
    </div>
  );
}

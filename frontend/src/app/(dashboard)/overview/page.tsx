"use client";

import { useTranslations } from "next-intl";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { formatNumber, formatDateTZ } from "@/lib/utils";
import { CurrencyDisplay } from "@/components/shared/CurrencyDisplay";
import { StatusBadge } from "@/components/shared/StatusBadge";
import { ComplianceHeatmap } from "@/components/charts/ComplianceHeatmap";
import type {
  ApiResponse,
  CapTableResponse,
  ShareTransaction,
  ComplianceStatusResponse,
} from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

// ---------------------------------------------------------------------------
// Skeleton helpers
// ---------------------------------------------------------------------------

function MetricCardSkeleton() {
  return (
    <div className="animate-pulse rounded-lg border bg-white p-6 shadow-sm">
      <div className="h-4 w-24 rounded bg-gray-200" />
      <div className="mt-3 h-8 w-32 rounded bg-gray-200" />
    </div>
  );
}

function ListItemSkeleton() {
  return (
    <div className="flex animate-pulse items-center justify-between py-3">
      <div className="space-y-2">
        <div className="h-4 w-40 rounded bg-gray-200" />
        <div className="h-3 w-24 rounded bg-gray-200" />
      </div>
      <div className="h-4 w-20 rounded bg-gray-200" />
    </div>
  );
}

function SectionSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="divide-y">
      {Array.from({ length: rows }).map((_, i) => (
        <ListItemSkeleton key={i} />
      ))}
    </div>
  );
}

// ---------------------------------------------------------------------------
// Error panel with retry
// ---------------------------------------------------------------------------

function ErrorPanel({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  const tc = useTranslations("common");
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-8 text-center">
      <p className="text-sm text-red-600">{message}</p>
      <button
        type="button"
        onClick={onRetry}
        className="rounded-md bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700"
      >
        {tc("retry")}
      </button>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Helper: days remaining
// ---------------------------------------------------------------------------

function daysRemaining(dueDate: string): number {
  const now = new Date();
  now.setHours(0, 0, 0, 0);
  const due = new Date(dueDate);
  due.setHours(0, 0, 0, 0);
  return Math.ceil((due.getTime() - now.getTime()) / (1000 * 60 * 60 * 24));
}

// ---------------------------------------------------------------------------
// Transaction type badge helper
// ---------------------------------------------------------------------------

const TX_TYPE_VARIANT: Record<string, "success" | "info" | "danger" | "warning" | "neutral"> = {
  issue: "success",
  transfer: "info",
  cancellation: "danger",
  split: "warning",
  bonus: "neutral",
};

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function OverviewPage() {
  const t = useTranslations("dashboard");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();

  // --- Queries ---

  const capTableQuery = useQuery({
    queryKey: ["capTable", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<CapTableResponse>>(
        `/api/v1/org/${orgId}/cap-table`
      ),
  });

  const transactionsQuery = useQuery({
    queryKey: ["recentTransactions", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<ShareTransaction[]>>(
        `/api/v1/org/${orgId}/cap-table/history`,
        { per_page: "5" }
      ),
  });

  const complianceQuery = useQuery({
    queryKey: ["complianceStatus", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<ComplianceStatusResponse>>(
        `/api/v1/org/${orgId}/compliance/status`
      ),
  });

  // --- Derived metrics ---

  const capTableData = capTableQuery.data?.data?.entries ?? [];
  const totalShares = capTableData.reduce(
    (sum, e) => sum + Number(e.total_shares),
    0
  );
  const uniqueShareholders = new Set(capTableData.map((e) => e.shareholder_id))
    .size;

  // Estimate share capital (par_value * total_shares summed, USD)
  const shareCapitalUSD = capTableData.reduce((sum, e) => {
    const pv = Number(e.par_value ?? 0);
    const shares = Number(e.total_shares);
    return sum + pv * shares;
  }, 0);

  const complianceStatus = complianceQuery.data?.data;
  const complianceItems = complianceStatus?.items ?? [];
  const complianceSummary = complianceStatus?.summary;
  const complianceScore =
    complianceSummary && complianceSummary.total > 0
      ? Math.round(
          (complianceSummary.submitted / complianceSummary.total) * 100
        )
      : 0;

  const transactions = transactionsQuery.data?.data ?? [];

  // Upcoming deadlines: non-submitted items sorted by due_date ascending, take 5
  const upcomingDeadlines = [...complianceItems]
    .filter((c) => c.status !== "submitted" && c.status !== "waived")
    .sort(
      (a, b) =>
        new Date(a.due_date).getTime() - new Date(b.due_date).getTime()
    )
    .slice(0, 5);

  // --- Render ---

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">{t("overviewTitle")}</h1>

      {/* ── Metric Cards ── */}
      <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-4">
        {capTableQuery.isPending ? (
          <>
            <MetricCardSkeleton />
            <MetricCardSkeleton />
            <MetricCardSkeleton />
          </>
        ) : capTableQuery.isError ? (
          <div className="col-span-full">
            <ErrorPanel
              message={tc("errorDescription")}
              onRetry={() => capTableQuery.refetch()}
            />
          </div>
        ) : (
          <>
            {/* Total Shares */}
            <div className="rounded-lg border bg-white p-6 shadow-sm">
              <p className="text-sm text-gray-500">{t("totalShares")}</p>
              <p className="mt-2 text-3xl font-bold">
                {formatNumber(totalShares)}
              </p>
            </div>

            {/* Shareholders */}
            <div className="rounded-lg border bg-white p-6 shadow-sm">
              <p className="text-sm text-gray-500">{t("shareholders")}</p>
              <p className="mt-2 text-3xl font-bold">
                {formatNumber(uniqueShareholders)}
              </p>
            </div>

            {/* Share Capital */}
            <div className="rounded-lg border bg-white p-6 shadow-sm">
              <p className="text-sm text-gray-500">{t("shareCapital")}</p>
              <p className="mt-2 text-2xl font-bold">
                <CurrencyDisplay amountUSD={shareCapitalUSD} />
              </p>
            </div>
          </>
        )}

        {/* Compliance Score */}
        {complianceQuery.isPending ? (
          <MetricCardSkeleton />
        ) : complianceQuery.isError ? (
          <div className="rounded-lg border bg-white p-6 shadow-sm">
            <ErrorPanel
              message={tc("errorDescription")}
              onRetry={() => complianceQuery.refetch()}
            />
          </div>
        ) : (
          <div className="rounded-lg border bg-white p-6 shadow-sm">
            <p className="text-sm text-gray-500">{t("complianceScore")}</p>
            <p className="mt-2 text-3xl font-bold">{complianceScore}%</p>
            <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-gray-200">
              <div
                className="h-full rounded-full bg-green-500 transition-all"
                style={{ width: `${complianceScore}%` }}
              />
            </div>
          </div>
        )}
      </div>

      {/* ── Two-column: Transactions + Deadlines ── */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* Recent Transactions */}
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <h2 className="mb-4 text-lg font-semibold text-gray-900">
            {t("recentTransactions")}
          </h2>

          {transactionsQuery.isPending ? (
            <SectionSkeleton />
          ) : transactionsQuery.isError ? (
            <ErrorPanel
              message={tc("errorDescription")}
              onRetry={() => transactionsQuery.refetch()}
            />
          ) : transactions.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-10 text-center">
              <p className="text-sm text-gray-500">{t("noTransactions")}</p>
            </div>
          ) : (
            <ul className="divide-y">
              {transactions.map((tx) => (
                <li
                  key={tx.id}
                  className="flex items-center justify-between py-3"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <StatusBadge
                        status={tx.transaction_type}
                        variant={TX_TYPE_VARIANT[tx.transaction_type]}
                      />
                      <span className="truncate text-sm font-medium text-gray-900">
                        {formatNumber(Number(tx.quantity))} {t("shares")}
                      </span>
                    </div>
                    <p className="mt-0.5 text-xs text-gray-500">
                      {formatDateTZ(tx.transaction_date)}
                    </p>
                  </div>
                  {tx.price_per_share && (
                    <CurrencyDisplay
                      amountUSD={
                        Number(tx.price_per_share) * Number(tx.quantity)
                      }
                      className="text-sm"
                    />
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>

        {/* Upcoming Deadlines */}
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <h2 className="mb-4 text-lg font-semibold text-gray-900">
            {t("upcomingDeadlines")}
          </h2>

          {complianceQuery.isPending ? (
            <SectionSkeleton />
          ) : complianceQuery.isError ? (
            <ErrorPanel
              message={tc("errorDescription")}
              onRetry={() => complianceQuery.refetch()}
            />
          ) : upcomingDeadlines.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-10 text-center">
              <p className="text-sm text-gray-500">{t("noDeadlines")}</p>
            </div>
          ) : (
            <ul className="divide-y">
              {upcomingDeadlines.map((item) => {
                const days = daysRemaining(item.due_date);
                let daysLabel: string;
                let daysClass: string;
                if (days < 0) {
                  daysLabel = t("overdue");
                  daysClass = "text-red-600 font-semibold";
                } else if (days === 0) {
                  daysLabel = t("dueToday");
                  daysClass = "text-yellow-600 font-semibold";
                } else {
                  daysLabel = `${days} ${t("daysLeft")}`;
                  daysClass =
                    days <= 7 ? "text-yellow-600" : "text-gray-500";
                }

                return (
                  <li
                    key={item.id}
                    className="flex items-center justify-between py-3"
                  >
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-medium text-gray-900">
                        {item.item_type.replace(/_/g, " ")}
                      </p>
                      <p className="mt-0.5 text-xs text-gray-500">
                        {formatDateTZ(item.due_date)}
                      </p>
                    </div>
                    <div className="flex items-center gap-2">
                      <span className={`text-xs ${daysClass}`}>
                        {daysLabel}
                      </span>
                      <StatusBadge status={item.status} />
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </div>

      {/* ── Compliance Heatmap ── */}
      {complianceQuery.isPending ? (
        <div className="animate-pulse rounded-lg border bg-white p-6 shadow-sm">
          <div className="mb-4 h-5 w-48 rounded bg-gray-200" />
          <div className="h-[200px] rounded bg-gray-100" />
        </div>
      ) : complianceQuery.isError ? (
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <ErrorPanel
            message={tc("errorDescription")}
            onRetry={() => complianceQuery.refetch()}
          />
        </div>
      ) : (
        <ComplianceHeatmap items={complianceItems} />
      )}
    </div>
  );
}

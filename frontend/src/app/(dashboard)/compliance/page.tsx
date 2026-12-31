"use client";

import { useState, useMemo, useCallback } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useMutation } from "@tanstack/react-query";
import {
  Shield,
  ShieldCheck,
  ShieldAlert,
  ShieldX,
  Calculator,
  FileText,
  CalendarClock,
  AlertTriangle,
} from "lucide-react";
import { api } from "@/lib/api";
import { cn, formatCurrencyTZS, formatDateTZ } from "@/lib/utils";
import { StatusBadge } from "@/components/shared/StatusBadge";
import type {
  ApiResponse,
  ComplianceItem,
  StampDutyCalculation,
} from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

// ---------- Skeletons ----------

function StatusCardSkeleton() {
  return (
    <div className="animate-pulse rounded-lg border bg-white p-5">
      <div className="h-4 w-24 rounded bg-gray-200 mb-3" />
      <div className="h-8 w-16 rounded bg-gray-200 mb-2" />
      <div className="h-3 w-32 rounded bg-gray-200" />
    </div>
  );
}

// ---------- Page ----------

export default function CompliancePage() {
  const t = useTranslations("compliance");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();

  const [stampDutyAmount, setStampDutyAmount] = useState("");
  const [stampDutyResult, setStampDutyResult] = useState<StampDutyCalculation | null>(null);

  // Fetch compliance items
  const {
    data: complianceData,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ["compliance", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<ComplianceItem[]>>(
        `/api/v1/org/${orgId}/compliance`
      ),
  });

  const items = complianceData?.data ?? [];

  // Compute status summary
  const statusSummary = useMemo(() => {
    const submitted = items.filter((i) => i.status === "submitted").length;
    const pending = items.filter((i) => i.status === "pending").length;
    const overdue = items.filter((i) => i.status === "overdue").length;
    const total = items.length;

    let overall: "compliant" | "needsAttention" | "nonCompliant" = "compliant";
    if (overdue > 0) overall = "nonCompliant";
    else if (pending > 0) overall = "needsAttention";

    return { submitted, pending, overdue, total, overall };
  }, [items]);

  // Upcoming deadlines (items with future due dates, sorted)
  const upcomingDeadlines = useMemo(() => {
    const now = new Date();
    return items
      .filter((i) => new Date(i.due_date) >= now || i.status === "overdue")
      .sort(
        (a, b) =>
          new Date(a.due_date).getTime() - new Date(b.due_date).getTime()
      );
  }, [items]);

  // Stamp duty calculation
  const stampDutyMutation = useMutation({
    mutationFn: (amount: number) =>
      api.post<ApiResponse<StampDutyCalculation>>(
        `/api/v1/org/${orgId}/compliance/stamp-duty`,
        { transfer_amount: amount }
      ),
    onSuccess: (data) => {
      setStampDutyResult(data.data);
    },
  });

  const handleCalculateStampDuty = useCallback(() => {
    const amount = parseFloat(stampDutyAmount);
    if (!isNaN(amount) && amount > 0) {
      stampDutyMutation.mutate(amount);
    }
  }, [stampDutyAmount, stampDutyMutation]);

  // Generate Form 14b
  const generateUboMutation = useMutation({
    mutationFn: () =>
      api.post(`/api/v1/org/${orgId}/compliance/ubo-report`),
  });

  // Draft annual return
  const draftAnnualReturnMutation = useMutation({
    mutationFn: () =>
      api.post(`/api/v1/org/${orgId}/compliance/annual-return`),
  });

  const overallConfig = {
    compliant: {
      icon: ShieldCheck,
      color: "text-green-600 bg-green-50 border-green-200",
      label: t("compliant"),
    },
    needsAttention: {
      icon: ShieldAlert,
      color: "text-amber-600 bg-amber-50 border-amber-200",
      label: t("needsAttention"),
    },
    nonCompliant: {
      icon: ShieldX,
      color: "text-red-600 bg-red-50 border-red-200",
      label: t("nonCompliant"),
    },
  };

  const current = overallConfig[statusSummary.overall];
  const OverallIcon = current.icon;

  return (
    <div className="space-y-6">
      {/* Header */}
      <h1 className="text-2xl font-bold text-gray-900">{t("title")}</h1>

      {/* Error state */}
      {isError && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-6 text-center">
          <p className="text-sm text-red-600">{tc("errorDescription")}</p>
          <button
            type="button"
            onClick={() => refetch()}
            className="mt-3 rounded-lg bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700"
          >
            {tc("retry")}
          </button>
        </div>
      )}

      {/* Status cards */}
      {isLoading ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <StatusCardSkeleton key={i} />
          ))}
        </div>
      ) : (
        !isError && (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {/* Overall status */}
            <div
              className={cn(
                "rounded-lg border p-5",
                current.color
              )}
            >
              <div className="flex items-center gap-2 mb-2">
                <OverallIcon className="h-5 w-5" />
                <span className="text-sm font-medium">{t("overallStatus")}</span>
              </div>
              <p className="text-xl font-bold">{current.label}</p>
            </div>

            {/* Submitted */}
            <div className="rounded-lg border bg-white p-5">
              <div className="flex items-center gap-2 mb-2">
                <ShieldCheck className="h-5 w-5 text-green-500" />
                <span className="text-sm font-medium text-gray-600">
                  {t("compliant")}
                </span>
              </div>
              <p className="text-3xl font-bold text-gray-900">
                {statusSummary.submitted}
              </p>
              <p className="text-xs text-gray-500 mt-1">
                / {statusSummary.total} items
              </p>
            </div>

            {/* Pending */}
            <div className="rounded-lg border bg-white p-5">
              <div className="flex items-center gap-2 mb-2">
                <ShieldAlert className="h-5 w-5 text-amber-500" />
                <span className="text-sm font-medium text-gray-600">
                  {t("needsAttention")}
                </span>
              </div>
              <p className="text-3xl font-bold text-gray-900">
                {statusSummary.pending}
              </p>
            </div>

            {/* Overdue */}
            <div className="rounded-lg border bg-white p-5">
              <div className="flex items-center gap-2 mb-2">
                <ShieldX className="h-5 w-5 text-red-500" />
                <span className="text-sm font-medium text-gray-600">
                  {t("nonCompliant")}
                </span>
              </div>
              <p className="text-3xl font-bold text-gray-900">
                {statusSummary.overdue}
              </p>
            </div>
          </div>
        )
      )}

      {/* Stamp Duty Calculator */}
      <div className="rounded-lg border bg-white p-6 shadow-sm">
        <div className="flex items-center gap-2 mb-4">
          <Calculator className="h-5 w-5 text-brand-600" />
          <h2 className="text-lg font-semibold text-gray-900">
            {t("stampDutyTitle")}
          </h2>
        </div>
        <div className="flex flex-col gap-4 sm:flex-row sm:items-end">
          <div className="flex-1">
            <label
              htmlFor="stamp-duty-amount"
              className="mb-1 block text-sm font-medium text-gray-700"
            >
              {t("transferAmount")}
            </label>
            <input
              id="stamp-duty-amount"
              type="number"
              value={stampDutyAmount}
              onChange={(e) => setStampDutyAmount(e.target.value)}
              placeholder="0"
              className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            />
          </div>
          <button
            type="button"
            onClick={handleCalculateStampDuty}
            disabled={
              !stampDutyAmount ||
              parseFloat(stampDutyAmount) <= 0 ||
              stampDutyMutation.isPending
            }
            className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {stampDutyMutation.isPending ? tc("loading") : t("calculateDuty")}
          </button>
        </div>
        {stampDutyResult && (
          <div className="mt-4 rounded-lg bg-gray-50 p-4">
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span className="text-gray-500">{t("dutyRate")}</span>
                <p className="font-semibold text-gray-900">
                  {(stampDutyResult.duty_rate * 100).toFixed(1)}%
                </p>
              </div>
              <div>
                <span className="text-gray-500">{t("dutyAmount")}</span>
                <p className="font-semibold text-gray-900">
                  {formatCurrencyTZS(stampDutyResult.duty_amount)}
                </p>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* UBO Report & Annual Return */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* UBO Report */}
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <div className="flex items-center gap-2 mb-3">
            <FileText className="h-5 w-5 text-brand-600" />
            <h2 className="text-lg font-semibold text-gray-900">
              {t("uboReportTitle")}
            </h2>
          </div>
          <p className="text-sm text-gray-600 mb-4">{t("uboDescription")}</p>
          <button
            type="button"
            onClick={() => generateUboMutation.mutate()}
            disabled={generateUboMutation.isPending}
            className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50"
          >
            {generateUboMutation.isPending
              ? tc("loading")
              : t("generateForm14b")}
          </button>
          {generateUboMutation.isSuccess && (
            <p className="mt-2 text-sm text-green-600">
              Report generated successfully.
            </p>
          )}
        </div>

        {/* Annual Return */}
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <div className="flex items-center gap-2 mb-3">
            <CalendarClock className="h-5 w-5 text-brand-600" />
            <h2 className="text-lg font-semibold text-gray-900">
              {t("annualReturnTitle")}
            </h2>
          </div>
          <p className="text-sm text-gray-600 mb-4">
            {t("annualReturnDescription")}
          </p>
          <button
            type="button"
            onClick={() => draftAnnualReturnMutation.mutate()}
            disabled={draftAnnualReturnMutation.isPending}
            className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50"
          >
            {draftAnnualReturnMutation.isPending
              ? tc("loading")
              : t("draftAnnualReturn")}
          </button>
          {draftAnnualReturnMutation.isSuccess && (
            <p className="mt-2 text-sm text-green-600">
              Annual return drafted successfully.
            </p>
          )}
        </div>
      </div>

      {/* Upcoming Deadlines */}
      <div className="rounded-lg border bg-white shadow-sm">
        <div className="border-b px-6 py-4">
          <h2 className="text-lg font-semibold text-gray-900">
            {t("upcomingDeadlines")}
          </h2>
        </div>
        {isLoading ? (
          <div className="p-6">
            <div className="animate-pulse space-y-3">
              {Array.from({ length: 3 }).map((_, i) => (
                <div key={i} className="h-12 rounded bg-gray-100" />
              ))}
            </div>
          </div>
        ) : upcomingDeadlines.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            <Shield className="mx-auto h-10 w-10 text-gray-300 mb-2" />
            <p className="text-sm">{t("noDeadlines")}</p>
          </div>
        ) : (
          <div className="divide-y">
            {upcomingDeadlines.map((item) => {
              const dueDate = new Date(item.due_date);
              const now = new Date();
              const daysUntil = Math.ceil(
                (dueDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24)
              );
              const isOverdue = daysUntil < 0;

              return (
                <div
                  key={item.id}
                  className="flex items-center justify-between px-6 py-3 hover:bg-gray-50 transition-colors"
                >
                  <div className="flex items-center gap-3">
                    {isOverdue && (
                      <AlertTriangle className="h-4 w-4 text-red-500" />
                    )}
                    <div>
                      <p className="text-sm font-medium text-gray-900 capitalize">
                        {item.item_type.replace(/_/g, " ")}
                      </p>
                      <p className="text-xs text-gray-500">
                        {t("dueDate")}: {formatDateTZ(item.due_date)}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-3">
                    {isOverdue ? (
                      <span className="text-xs font-medium text-red-600">
                        {Math.abs(daysUntil)}d overdue
                      </span>
                    ) : (
                      <span className="text-xs text-gray-500">
                        {daysUntil}d left
                      </span>
                    )}
                    <StatusBadge status={item.status} />
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}

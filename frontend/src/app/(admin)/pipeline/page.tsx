"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { AnimatePresence, motion } from "framer-motion";
import { api } from "@/lib/api";
import { cn, formatDateTZ } from "@/lib/utils";
import type {
  ApiResponse,
  OnboardingCase,
  OnboardingStage,
  PipelineBoard,
} from "@/types/api";

const STAGES: OnboardingStage[] = [
  "collection",
  "digitization",
  "verification",
  "live",
];

const STAGE_COLORS: Record<OnboardingStage, string> = {
  collection: "border-t-amber-500",
  digitization: "border-t-blue-500",
  verification: "border-t-purple-500",
  live: "border-t-green-500",
};

const STAGE_BG: Record<OnboardingStage, string> = {
  collection: "bg-amber-50",
  digitization: "bg-blue-50",
  verification: "bg-purple-50",
  live: "bg-green-50",
};

export default function PipelinePage() {
  const t = useTranslations("admin");
  const tc = useTranslations("common");
  const queryClient = useQueryClient();
  const [selectedCase, setSelectedCase] = useState<OnboardingCase | null>(null);

  const {
    data: board,
    isLoading,
    error,
  } = useQuery({
    queryKey: ["admin", "pipeline"],
    queryFn: () =>
      api.get<ApiResponse<PipelineBoard>>("/api/v1/admin/pipeline"),
    select: (res) => res.data,
  });

  const updateStageMutation = useMutation({
    mutationFn: ({
      caseId,
      stage,
    }: {
      caseId: string;
      stage: OnboardingStage;
    }) =>
      api.patch<ApiResponse<OnboardingCase>>(
        `/api/v1/admin/pipeline/${caseId}/stage`,
        { stage }
      ),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "pipeline"] });
      setSelectedCase(null);
    },
  });

  const getCasesForStage = useCallback(
    (stage: OnboardingStage): OnboardingCase[] => {
      if (!board) return [];
      return board[stage] ?? [];
    },
    [board]
  );

  const handleMoveToStage = useCallback(
    (caseItem: OnboardingCase, targetStage: OnboardingStage) => {
      updateStageMutation.mutate({
        caseId: caseItem.id,
        stage: targetStage,
      });
    },
    [updateStageMutation]
  );

  if (isLoading) {
    return (
      <div className="flex min-h-[400px] items-center justify-center">
        <div className="text-center">
          <div className="mx-auto mb-4 h-8 w-8 animate-spin rounded-full border-4 border-blue-500 border-t-transparent" />
          <p className="text-sm text-gray-500">{tc("loading")}</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex min-h-[400px] items-center justify-center">
        <div className="text-center">
          <p className="mb-2 text-sm font-medium text-red-600">
            {tc("error")}
          </p>
          <p className="text-sm text-gray-500">{tc("errorDescription")}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">{t("pipelineTitle")}</h1>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        {STAGES.map((stage) => {
          const cases = getCasesForStage(stage);
          return (
            <div
              key={stage}
              className={cn(
                "rounded-lg border border-t-4 bg-gray-50 p-4",
                STAGE_COLORS[stage]
              )}
            >
              <div className="mb-4 flex items-center justify-between">
                <h2 className="text-sm font-semibold uppercase text-gray-600">
                  {t(stage)}
                </h2>
                <span className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-gray-200 text-xs font-medium text-gray-700">
                  {cases.length}
                </span>
              </div>

              <div className="space-y-3">
                <AnimatePresence mode="popLayout">
                  {cases.length === 0 ? (
                    <p className="py-8 text-center text-sm text-gray-400">
                      {t("noItems")}
                    </p>
                  ) : (
                    cases.map((caseItem) => (
                      <motion.div
                        key={caseItem.id}
                        layout
                        initial={{ opacity: 0, scale: 0.95 }}
                        animate={{ opacity: 1, scale: 1 }}
                        exit={{ opacity: 0, scale: 0.95 }}
                        transition={{ duration: 0.2 }}
                      >
                        <button
                          type="button"
                          onClick={() => setSelectedCase(caseItem)}
                          className={cn(
                            "w-full rounded-md border bg-white p-3 text-left shadow-sm transition-shadow hover:shadow-md",
                            selectedCase?.id === caseItem.id &&
                              "ring-2 ring-blue-500"
                          )}
                        >
                          <p className="text-sm font-medium text-gray-900">
                            {caseItem.org_name}
                          </p>
                          <p className="mt-1 text-xs text-gray-500">
                            {t("assignedTo")}:{" "}
                            {caseItem.assigned_name ?? t("unassigned")}
                          </p>
                          <p className="mt-1 text-xs text-gray-400">
                            {formatDateTZ(caseItem.updated_at)}
                          </p>
                        </button>
                      </motion.div>
                    ))
                  )}
                </AnimatePresence>
              </div>
            </div>
          );
        })}
      </div>

      {/* Detail panel */}
      <AnimatePresence>
        {selectedCase && (
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 20 }}
            className="rounded-lg border bg-white p-6 shadow-sm"
          >
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-lg font-semibold">{t("caseDetails")}</h3>
              <button
                type="button"
                onClick={() => setSelectedCase(null)}
                className="rounded-md p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600"
                aria-label={tc("close")}
              >
                <svg
                  className="h-5 w-5"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M6 18L18 6M6 6l12 12"
                  />
                </svg>
              </button>
            </div>

            <dl className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <div>
                <dt className="text-xs font-medium text-gray-500">
                  {t("orgName")}
                </dt>
                <dd className="mt-1 text-sm text-gray-900">
                  {selectedCase.org_name}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-gray-500">
                  {t("stage")}
                </dt>
                <dd className="mt-1">
                  <span
                    className={cn(
                      "inline-block rounded-full px-2 py-0.5 text-xs font-medium",
                      STAGE_BG[selectedCase.stage],
                      "text-gray-800"
                    )}
                  >
                    {t(selectedCase.stage)}
                  </span>
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-gray-500">
                  {t("assignedTo")}
                </dt>
                <dd className="mt-1 text-sm text-gray-900">
                  {selectedCase.assigned_name ?? t("unassigned")}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-gray-500">
                  {t("createdAt")}
                </dt>
                <dd className="mt-1 text-sm text-gray-900">
                  {formatDateTZ(selectedCase.created_at)}
                </dd>
              </div>
              <div>
                <dt className="text-xs font-medium text-gray-500">
                  {t("updatedAt")}
                </dt>
                <dd className="mt-1 text-sm text-gray-900">
                  {formatDateTZ(selectedCase.updated_at)}
                </dd>
              </div>
              {selectedCase.notes && (
                <div className="sm:col-span-2 lg:col-span-3">
                  <dt className="text-xs font-medium text-gray-500">
                    {t("notes")}
                  </dt>
                  <dd className="mt-1 text-sm text-gray-900">
                    {selectedCase.notes}
                  </dd>
                </div>
              )}
            </dl>

            {/* Move to stage buttons */}
            <div className="mt-6 flex flex-wrap gap-2">
              {STAGES.filter((s) => s !== selectedCase.stage).map(
                (targetStage) => (
                  <button
                    key={targetStage}
                    type="button"
                    disabled={updateStageMutation.isPending}
                    onClick={() => handleMoveToStage(selectedCase, targetStage)}
                    className={cn(
                      "rounded-md border px-3 py-1.5 text-sm font-medium transition-colors",
                      "hover:bg-gray-100 disabled:cursor-not-allowed disabled:opacity-50"
                    )}
                  >
                    {t("moveTo", { stage: t(targetStage) })}
                  </button>
                )
              )}
            </div>

            {updateStageMutation.isError && (
              <p className="mt-3 text-sm text-red-600">
                {t("stageUpdateFailed")}
              </p>
            )}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

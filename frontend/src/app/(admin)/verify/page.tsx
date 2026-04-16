"use client";

import { useCallback, useMemo, useState } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { cn, formatDateTZ } from "@/lib/utils";
import type {
  ApiResponse,
  BRELAInfo,
  OnboardingCase,
  PipelineBoard,
  VerificationData,
  VerificationOrg,
} from "@/types/api";

export default function VerifyPage() {
  const t = useTranslations("admin");
  const tc = useTranslations("common");
  const queryClient = useQueryClient();
  const [selectedOrgId, setSelectedOrgId] = useState<string | null>(null);

  // Fetch pipeline to get orgs in verification stage.
  const { data: board, isLoading: boardLoading } = useQuery({
    queryKey: ["admin", "pipeline"],
    queryFn: () =>
      api.get<ApiResponse<PipelineBoard>>("/api/v1/admin/pipeline"),
    select: (res) => res.data,
  });

  const verificationCases = useMemo(
    () => board?.verification ?? [],
    [board]
  );

  // Fetch verification data for selected org.
  const {
    data: verificationData,
    isLoading: verifyLoading,
    error: verifyError,
  } = useQuery({
    queryKey: ["admin", "verify", selectedOrgId],
    queryFn: () =>
      api.get<ApiResponse<VerificationData>>(
        `/api/v1/admin/verify/${selectedOrgId}`
      ),
    select: (res) => res.data,
    enabled: !!selectedOrgId,
  });

  const approveMutation = useMutation({
    mutationFn: (orgId: string) =>
      api.post<ApiResponse<{ approved: boolean }>>(
        `/api/v1/admin/verify/${orgId}/approve`
      ),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["admin", "pipeline"] });
      queryClient.invalidateQueries({
        queryKey: ["admin", "verify", selectedOrgId],
      });
      setSelectedOrgId(null);
    },
  });

  const handleApprove = useCallback(() => {
    if (!selectedOrgId) return;
    if (!window.confirm(t("approveConfirm"))) return;
    approveMutation.mutate(selectedOrgId);
  }, [selectedOrgId, approveMutation, t]);

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">{t("verifyTitle")}</h1>

      {/* Org selector from verification stage */}
      <div className="flex flex-wrap gap-2">
        {boardLoading ? (
          <p className="text-sm text-gray-500">{tc("loading")}</p>
        ) : verificationCases.length === 0 ? (
          <p className="text-sm text-gray-400">{t("noItems")}</p>
        ) : (
          verificationCases.map((c: OnboardingCase) => (
            <button
              key={c.id}
              type="button"
              onClick={() => setSelectedOrgId(c.org_id)}
              className={cn(
                "rounded-md border px-3 py-2 text-sm font-medium transition-colors",
                selectedOrgId === c.org_id
                  ? "border-blue-500 bg-blue-50 text-blue-700"
                  : "border-gray-300 bg-white text-gray-700 hover:bg-gray-50"
              )}
            >
              {c.org_name}
            </button>
          ))
        )}
      </div>

      {!selectedOrgId && (
        <div className="flex min-h-[300px] items-center justify-center rounded-lg border bg-gray-50">
          <p className="text-sm text-gray-400">{t("selectOrg")}</p>
        </div>
      )}

      {selectedOrgId && verifyLoading && (
        <div className="flex min-h-[300px] items-center justify-center">
          <div className="text-center">
            <div className="mx-auto mb-4 h-8 w-8 animate-spin rounded-full border-4 border-blue-500 border-t-transparent" />
            <p className="text-sm text-gray-500">{tc("loading")}</p>
          </div>
        </div>
      )}

      {selectedOrgId && verifyError && (
        <div className="flex min-h-[300px] items-center justify-center">
          <p className="text-sm text-red-600">{tc("error")}</p>
        </div>
      )}

      {selectedOrgId && verificationData && (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
          {/* Left panel: Document viewer */}
          <div className="space-y-4">
            <h2 className="text-lg font-semibold">{t("documentViewer")}</h2>
            {verificationData.documents.length === 0 ? (
              <div className="flex min-h-[300px] items-center justify-center rounded-lg border bg-gray-50">
                <p className="text-sm text-gray-400">{t("noDocuments")}</p>
              </div>
            ) : (
              <div className="space-y-3">
                {verificationData.documents.map((doc) => {
                  const isPdf = doc.mime_type?.includes("pdf");
                  const isImage =
                    doc.mime_type?.startsWith("image/") ?? false;

                  return (
                    <div
                      key={doc.id}
                      className="rounded-lg border bg-white p-4"
                    >
                      <div className="mb-2 flex items-center justify-between">
                        <div>
                          <p className="text-sm font-medium text-gray-900">
                            {doc.title}
                          </p>
                          <p className="text-xs text-gray-500">
                            {doc.document_type}
                          </p>
                        </div>
                        <a
                          href={doc.file_path}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="text-sm font-medium text-blue-600 hover:text-blue-800"
                        >
                          {tc("view")}
                        </a>
                      </div>
                      {isPdf && (
                        <iframe
                          src={doc.file_path}
                          className="h-[400px] w-full rounded border"
                          title={doc.title}
                        />
                      )}
                      {isImage && (
                        <img
                          src={doc.file_path}
                          alt={doc.title}
                          className="max-h-[400px] w-full rounded border object-contain"
                        />
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Right panel: Data entry + BRELA comparison */}
          <div className="space-y-4">
            {/* Organization details */}
            <h2 className="text-lg font-semibold">{t("dataEntry")}</h2>
            <OrgDetailsPanel org={verificationData.organization} />

            {/* BRELA data comparison */}
            <h2 className="text-lg font-semibold">{t("brelaData")}</h2>
            {verificationData.brela_data ? (
              <BRELAComparisonPanel
                org={verificationData.organization}
                brela={verificationData.brela_data}
              />
            ) : (
              <div className="rounded-lg border bg-gray-50 p-4">
                <p className="text-sm text-gray-400">{t("noBrelaData")}</p>
              </div>
            )}

            {/* Action buttons */}
            <div className="flex gap-3 pt-4">
              <button
                type="button"
                onClick={handleApprove}
                disabled={approveMutation.isPending}
                className="rounded-md bg-green-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-green-700 disabled:cursor-not-allowed disabled:opacity-50"
              >
                {approveMutation.isPending ? tc("loading") : t("approve")}
              </button>
              <button
                type="button"
                className="rounded-md border border-amber-500 px-4 py-2 text-sm font-medium text-amber-700 transition-colors hover:bg-amber-50"
              >
                {t("requestCorrection")}
              </button>
            </div>

            {approveMutation.isError && (
              <p className="text-sm text-red-600">{t("approveFailed")}</p>
            )}
            {approveMutation.isSuccess && (
              <p className="text-sm text-green-600">{t("approved")}</p>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

// --- Sub-components ---

function OrgDetailsPanel({ org }: { org: VerificationOrg }) {
  const t = useTranslations("admin");

  const fields: { label: string; value: string | undefined }[] = [
    { label: t("companyName"), value: org.name },
    { label: t("registrationNumber"), value: org.brela_number },
    {
      label: t("incorporationDate"),
      value: org.incorporation_date
        ? formatDateTZ(org.incorporation_date)
        : undefined,
    },
    { label: t("shareCapital"), value: org.share_capital },
    { label: t("currency"), value: org.currency },
    { label: t("status"), value: org.status },
  ];

  return (
    <div className="rounded-lg border bg-white p-4">
      <dl className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {fields.map((f) => (
          <div key={f.label}>
            <dt className="text-xs font-medium text-gray-500">{f.label}</dt>
            <dd className="mt-0.5 text-sm text-gray-900">{f.value ?? "-"}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

function BRELAComparisonPanel({
  org,
  brela,
}: {
  org: VerificationOrg;
  brela: BRELAInfo;
}) {
  const t = useTranslations("admin");

  const comparisons: {
    label: string;
    orgValue: string | undefined;
    brelaValue: string | undefined;
  }[] = [
    {
      label: t("companyName"),
      orgValue: org.name,
      brelaValue: brela.company_name,
    },
    {
      label: t("registrationNumber"),
      orgValue: org.brela_number,
      brelaValue: brela.registration_number,
    },
    {
      label: t("incorporationDate"),
      orgValue: org.incorporation_date,
      brelaValue: brela.incorporation_date,
    },
    {
      label: t("shareCapital"),
      orgValue: org.share_capital,
      brelaValue: brela.share_capital,
    },
    {
      label: t("status"),
      orgValue: org.status,
      brelaValue: brela.status,
    },
  ];

  return (
    <div className="rounded-lg border bg-white p-4">
      <div className="space-y-3">
        {comparisons.map((c) => {
          const orgNorm = (c.orgValue ?? "").toLowerCase().trim();
          const brelaNorm = (c.brelaValue ?? "").toLowerCase().trim();
          const matches =
            orgNorm === brelaNorm || (!c.orgValue && !c.brelaValue);
          const hasValues = !!(c.orgValue || c.brelaValue);

          return (
            <div key={c.label} className="rounded-md border p-3">
              <div className="mb-1 flex items-center justify-between">
                <span className="text-xs font-medium text-gray-500">
                  {c.label}
                </span>
                {hasValues && (
                  <span
                    className={cn(
                      "text-xs font-medium",
                      matches ? "text-green-600" : "text-red-600"
                    )}
                  >
                    {matches ? t("dataMatch") : t("discrepancyFound")}
                  </span>
                )}
              </div>
              <div className="grid grid-cols-2 gap-2">
                <div>
                  <p className="text-[10px] uppercase text-gray-400">
                    {t("dataEntry")}
                  </p>
                  <p
                    className={cn(
                      "text-sm",
                      !matches && hasValues
                        ? "font-medium text-red-700"
                        : "text-gray-900"
                    )}
                  >
                    {c.orgValue || "-"}
                  </p>
                </div>
                <div>
                  <p className="text-[10px] uppercase text-gray-400">
                    {t("brelaData")}
                  </p>
                  <p
                    className={cn(
                      "text-sm",
                      !matches && hasValues
                        ? "font-medium text-red-700"
                        : "text-gray-900"
                    )}
                  >
                    {c.brelaValue || "-"}
                  </p>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

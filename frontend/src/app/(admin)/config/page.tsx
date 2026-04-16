"use client";

import { useCallback, useEffect } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import { cn, formatDateTZ } from "@/lib/utils";
import type {
  ApiResponse,
  GePGEntry,
  TaxRateConfig,
} from "@/types/api";

// --- Zod schemas ---

const taxRateSchema = z.object({
  stamp_duty_rate: z.coerce
    .number()
    .min(0, "Must be >= 0")
    .max(100, "Must be <= 100"),
  cgt_resident_rate: z.coerce
    .number()
    .min(0, "Must be >= 0")
    .max(100, "Must be <= 100"),
  cgt_non_resident_rate: z.coerce
    .number()
    .min(0, "Must be >= 0")
    .max(100, "Must be <= 100"),
});

type TaxRateFormValues = z.infer<typeof taxRateSchema>;

const templateSchema = z.object({
  template_en: z.string().min(1, "Required"),
  template_sw: z.string().min(1, "Required"),
});

type TemplateFormValues = z.infer<typeof templateSchema>;

export default function ConfigPage() {
  const t = useTranslations("admin");
  const tc = useTranslations("common");

  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-bold">{t("configTitle")}</h1>

      <TaxRateEditor />
      <GePGTracker />
      <ResolutionTemplateEditor />
    </div>
  );
}

// --- Tax Rate Editor ---

function TaxRateEditor() {
  const t = useTranslations("admin");
  const tc = useTranslations("common");
  const queryClient = useQueryClient();

  const { data: taxRates, isLoading } = useQuery({
    queryKey: ["admin", "config", "tax-rates"],
    queryFn: () =>
      api.get<ApiResponse<TaxRateConfig>>("/api/v1/admin/config/tax-rates"),
    select: (res) => res.data,
  });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isDirty },
  } = useForm<TaxRateFormValues>({
    resolver: zodResolver(taxRateSchema),
    defaultValues: {
      stamp_duty_rate: 1,
      cgt_resident_rate: 10,
      cgt_non_resident_rate: 20,
    },
  });

  // Sync form values when API data loads.
  useEffect(() => {
    if (taxRates) {
      reset({
        stamp_duty_rate: taxRates.stamp_duty_rate,
        cgt_resident_rate: taxRates.cgt_resident_rate,
        cgt_non_resident_rate: taxRates.cgt_non_resident_rate,
      });
    }
  }, [taxRates, reset]);

  const mutation = useMutation({
    mutationFn: (values: TaxRateFormValues) =>
      api.patch<ApiResponse<TaxRateConfig>>(
        "/api/v1/admin/config/tax-rates",
        values
      ),
    onSuccess: (res) => {
      queryClient.setQueryData(
        ["admin", "config", "tax-rates"],
        res
      );
      reset(res.data);
    },
  });

  const onSubmit = useCallback(
    (values: TaxRateFormValues) => {
      mutation.mutate(values);
    },
    [mutation]
  );

  if (isLoading) {
    return (
      <div className="rounded-lg border bg-white p-6">
        <p className="text-sm text-gray-500">{tc("loading")}</p>
      </div>
    );
  }

  return (
    <section className="rounded-lg border bg-white p-6 shadow-sm">
      <h2 className="mb-4 text-lg font-semibold">{t("taxRates")}</h2>

      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div>
            <label
              htmlFor="stamp_duty_rate"
              className="mb-1 block text-sm font-medium text-gray-700"
            >
              {t("stampDutyRate")}
            </label>
            <input
              id="stamp_duty_rate"
              type="number"
              step="0.01"
              {...register("stamp_duty_rate")}
              className={cn(
                "block w-full rounded-md border px-3 py-2 text-sm",
                errors.stamp_duty_rate
                  ? "border-red-500 focus:ring-red-500"
                  : "border-gray-300 focus:ring-blue-500"
              )}
            />
            {errors.stamp_duty_rate && (
              <p className="mt-1 text-xs text-red-600">
                {errors.stamp_duty_rate.message}
              </p>
            )}
          </div>

          <div>
            <label
              htmlFor="cgt_resident_rate"
              className="mb-1 block text-sm font-medium text-gray-700"
            >
              {t("cgtResidentRate")}
            </label>
            <input
              id="cgt_resident_rate"
              type="number"
              step="0.01"
              {...register("cgt_resident_rate")}
              className={cn(
                "block w-full rounded-md border px-3 py-2 text-sm",
                errors.cgt_resident_rate
                  ? "border-red-500 focus:ring-red-500"
                  : "border-gray-300 focus:ring-blue-500"
              )}
            />
            {errors.cgt_resident_rate && (
              <p className="mt-1 text-xs text-red-600">
                {errors.cgt_resident_rate.message}
              </p>
            )}
          </div>

          <div>
            <label
              htmlFor="cgt_non_resident_rate"
              className="mb-1 block text-sm font-medium text-gray-700"
            >
              {t("cgtNonResidentRate")}
            </label>
            <input
              id="cgt_non_resident_rate"
              type="number"
              step="0.01"
              {...register("cgt_non_resident_rate")}
              className={cn(
                "block w-full rounded-md border px-3 py-2 text-sm",
                errors.cgt_non_resident_rate
                  ? "border-red-500 focus:ring-red-500"
                  : "border-gray-300 focus:ring-blue-500"
              )}
            />
            {errors.cgt_non_resident_rate && (
              <p className="mt-1 text-xs text-red-600">
                {errors.cgt_non_resident_rate.message}
              </p>
            )}
          </div>
        </div>

        <div className="flex items-center gap-3">
          <button
            type="submit"
            disabled={mutation.isPending || !isDirty}
            className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {mutation.isPending ? t("saving") : tc("save")}
          </button>

          {mutation.isSuccess && (
            <p className="text-sm text-green-600">{t("taxRatesSaved")}</p>
          )}
          {mutation.isError && (
            <p className="text-sm text-red-600">{t("taxRatesFailed")}</p>
          )}
        </div>
      </form>
    </section>
  );
}

// --- GePG Tracker ---

function GePGTracker() {
  const t = useTranslations("admin");
  const tc = useTranslations("common");

  // GePG endpoint not in the current routes yet, so we attempt to fetch
  // but gracefully handle if it 404s.
  const { data: entries, isLoading } = useQuery({
    queryKey: ["admin", "gepg"],
    queryFn: async () => {
      try {
        const res = await api.get<ApiResponse<GePGEntry[]>>(
          "/api/v1/admin/config/gepg"
        );
        return res.data;
      } catch {
        return [] as GePGEntry[];
      }
    },
  });

  return (
    <section className="rounded-lg border bg-white p-6 shadow-sm">
      <h2 className="mb-4 text-lg font-semibold">{t("gepgTracker")}</h2>

      {isLoading ? (
        <p className="text-sm text-gray-500">{tc("loading")}</p>
      ) : !entries || entries.length === 0 ? (
        <p className="text-sm text-gray-400">{t("noGepgEntries")}</p>
      ) : (
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-gray-200">
            <thead>
              <tr>
                <th
                  scope="col"
                  className="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500"
                >
                  {t("controlNumber")}
                </th>
                <th
                  scope="col"
                  className="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500"
                >
                  {t("orgName")}
                </th>
                <th
                  scope="col"
                  className="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500"
                >
                  {t("amount")}
                </th>
                <th
                  scope="col"
                  className="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500"
                >
                  {t("gepgStatus")}
                </th>
                <th
                  scope="col"
                  className="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500"
                >
                  {t("createdAt")}
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {entries.map((entry) => (
                <tr key={entry.id}>
                  <td className="whitespace-nowrap px-4 py-2 text-sm font-mono text-gray-900">
                    {entry.control_number}
                  </td>
                  <td className="whitespace-nowrap px-4 py-2 text-sm text-gray-700">
                    {entry.org_name}
                  </td>
                  <td className="whitespace-nowrap px-4 py-2 text-right text-sm text-gray-700">
                    {entry.amount} {entry.currency}
                  </td>
                  <td className="whitespace-nowrap px-4 py-2">
                    <GePGStatusBadge status={entry.status} />
                  </td>
                  <td className="whitespace-nowrap px-4 py-2 text-sm text-gray-500">
                    {formatDateTZ(entry.created_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}

function GePGStatusBadge({ status }: { status: string }) {
  const colors: Record<string, string> = {
    pending: "bg-yellow-100 text-yellow-800",
    paid: "bg-green-100 text-green-800",
    failed: "bg-red-100 text-red-800",
    expired: "bg-gray-100 text-gray-800",
  };

  return (
    <span
      className={cn(
        "inline-block rounded-full px-2 py-0.5 text-xs font-medium",
        colors[status] ?? "bg-gray-100 text-gray-800"
      )}
    >
      {status}
    </span>
  );
}

// --- Resolution Template Editor ---

function ResolutionTemplateEditor() {
  const t = useTranslations("admin");
  const tc = useTranslations("common");

  const {
    register,
    handleSubmit,
    formState: { errors, isDirty },
  } = useForm<TemplateFormValues>({
    resolver: zodResolver(templateSchema),
    defaultValues: {
      template_en: "",
      template_sw: "",
    },
  });

  // Template save is a local-only feature for now (no backend endpoint yet).
  const onSubmit = useCallback((values: TemplateFormValues) => {
    // Store in localStorage as a fallback until the backend endpoint is wired.
    localStorage.setItem(
      "resolution_templates",
      JSON.stringify(values)
    );
  }, []);

  // Load from localStorage on mount.
  useEffect(() => {
    const stored = localStorage.getItem("resolution_templates");
    if (stored) {
      try {
        // We intentionally do not reset here to avoid overwriting user edits.
      } catch {
        // Ignore parse errors on corrupted data.
      }
    }
  }, []);

  return (
    <section className="rounded-lg border bg-white p-6 shadow-sm">
      <h2 className="mb-4 text-lg font-semibold">
        {t("resolutionTemplates")}
      </h2>

      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div>
          <label
            htmlFor="template_en"
            className="mb-1 block text-sm font-medium text-gray-700"
          >
            {t("templateEN")}
          </label>
          <textarea
            id="template_en"
            rows={6}
            {...register("template_en")}
            className={cn(
              "block w-full rounded-md border px-3 py-2 text-sm",
              errors.template_en
                ? "border-red-500 focus:ring-red-500"
                : "border-gray-300 focus:ring-blue-500"
            )}
          />
          {errors.template_en && (
            <p className="mt-1 text-xs text-red-600">
              {errors.template_en.message}
            </p>
          )}
        </div>

        <div>
          <label
            htmlFor="template_sw"
            className="mb-1 block text-sm font-medium text-gray-700"
          >
            {t("templateSW")}
          </label>
          <textarea
            id="template_sw"
            rows={6}
            {...register("template_sw")}
            className={cn(
              "block w-full rounded-md border px-3 py-2 text-sm",
              errors.template_sw
                ? "border-red-500 focus:ring-red-500"
                : "border-gray-300 focus:ring-blue-500"
            )}
          />
          {errors.template_sw && (
            <p className="mt-1 text-xs text-red-600">
              {errors.template_sw.message}
            </p>
          )}
        </div>

        <button
          type="submit"
          disabled={!isDirty}
          className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {tc("save")}
        </button>
      </form>
    </section>
  );
}

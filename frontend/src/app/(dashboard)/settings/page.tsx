"use client";

import { useCallback, useEffect } from "react";
import { useTranslations } from "next-intl";
import { useQuery } from "@tanstack/react-query";
import { useForm, Controller } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import { formatDateTZ } from "@/lib/utils";
import type { ApiResponse, Organization } from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

// ---------- Zod schema for preferences ----------

const preferencesSchema = z.object({
  language: z.enum(["en", "sw"]),
  defaultCurrency: z.enum(["USD", "TZS"]),
  emailNotifications: z.boolean(),
  whatsappNotifications: z.boolean(),
});

type PreferencesForm = z.infer<typeof preferencesSchema>;

// ---------- Skeleton ----------

function SectionSkeleton() {
  return (
    <div className="animate-pulse space-y-3 rounded-lg border bg-white p-6 shadow-sm">
      <div className="h-5 w-40 rounded bg-gray-200" />
      <div className="h-4 w-full rounded bg-gray-100" />
      <div className="h-4 w-3/4 rounded bg-gray-100" />
    </div>
  );
}

// ---------- Page ----------

export default function SettingsPage() {
  const t = useTranslations("settings");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();

  // Fetch org data
  const orgQuery = useQuery({
    queryKey: ["org-info", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<Organization>>(`/api/v1/org/${orgId}`),
  });

  const org = orgQuery.data?.data;

  // Form
  const {
    control,
    handleSubmit,
    watch,
    formState: { isDirty },
  } = useForm<PreferencesForm>({
    resolver: zodResolver(preferencesSchema),
    defaultValues: {
      language: "en",
      defaultCurrency: "USD",
      emailNotifications: true,
      whatsappNotifications: false,
    },
  });

  const selectedLanguage = watch("language");

  // When language changes, update the page (in a real app this would set the next-intl locale cookie)
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.documentElement.lang = selectedLanguage;
    }
  }, [selectedLanguage]);

  const onSubmit = useCallback((data: PreferencesForm) => {
    // In a real implementation, this would POST to /api/v1/user/preferences
    // and set the next-intl locale cookie for language switching.
    // For now we just store in localStorage.
    localStorage.setItem("mastercap_preferences", JSON.stringify(data));
  }, []);

  const labelClass = "block text-sm font-medium text-gray-700";
  const radioGroupClass = "flex items-center gap-6 mt-2";
  const radioLabelClass = "flex items-center gap-2 text-sm text-gray-700 cursor-pointer";

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold text-gray-900">{t("title")}</h1>

      {/* Section A: Company Information (read-only) */}
      {orgQuery.isPending ? (
        <SectionSkeleton />
      ) : (
        <section
          className="rounded-lg border bg-white p-6 shadow-sm"
          aria-labelledby="company-info-heading"
        >
          <h2 id="company-info-heading" className="text-lg font-semibold text-gray-900 mb-4">
            {t("companyInfo")}
          </h2>
          <dl className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <dt className="text-sm text-gray-500">{t("orgName")}</dt>
              <dd className="mt-1 text-sm font-medium text-gray-900">
                {org?.name ?? "—"}
              </dd>
            </div>
            <div>
              <dt className="text-sm text-gray-500">{t("brelaNumber")}</dt>
              <dd className="mt-1 text-sm font-medium text-gray-900">
                {org?.brela_number ?? "—"}
              </dd>
            </div>
            <div>
              <dt className="text-sm text-gray-500">{t("incorporationDate")}</dt>
              <dd className="mt-1 text-sm font-medium text-gray-900">
                {org?.incorporation_date
                  ? formatDateTZ(org.incorporation_date)
                  : "—"}
              </dd>
            </div>
            <div>
              <dt className="text-sm text-gray-500">{t("shareCapital")}</dt>
              <dd className="mt-1 text-sm font-medium text-gray-900">
                {org?.share_capital ?? "—"}{" "}
                {org?.currency ?? ""}
              </dd>
            </div>
          </dl>
        </section>
      )}

      {/* Preferences form */}
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
        {/* Section B: Language */}
        <section
          className="rounded-lg border bg-white p-6 shadow-sm"
          aria-labelledby="language-heading"
        >
          <h2 id="language-heading" className="text-lg font-semibold text-gray-900 mb-4">
            {t("language")}
          </h2>
          <Controller
            name="language"
            control={control}
            render={({ field }) => (
              <fieldset>
                <legend className="sr-only">{t("language")}</legend>
                <div className={radioGroupClass}>
                  <label className={radioLabelClass}>
                    <input
                      type="radio"
                      value="en"
                      checked={field.value === "en"}
                      onChange={() => field.onChange("en")}
                      className="h-4 w-4 text-brand-600 focus:ring-brand-500"
                    />
                    {t("languageEN")}
                  </label>
                  <label className={radioLabelClass}>
                    <input
                      type="radio"
                      value="sw"
                      checked={field.value === "sw"}
                      onChange={() => field.onChange("sw")}
                      className="h-4 w-4 text-brand-600 focus:ring-brand-500"
                    />
                    {t("languageSW")}
                  </label>
                </div>
              </fieldset>
            )}
          />
        </section>

        {/* Section C: Default Currency */}
        <section
          className="rounded-lg border bg-white p-6 shadow-sm"
          aria-labelledby="currency-heading"
        >
          <h2 id="currency-heading" className="text-lg font-semibold text-gray-900 mb-4">
            {t("currency")}
          </h2>
          <Controller
            name="defaultCurrency"
            control={control}
            render={({ field }) => (
              <fieldset>
                <legend className="sr-only">{t("currency")}</legend>
                <div className={radioGroupClass}>
                  <label className={radioLabelClass}>
                    <input
                      type="radio"
                      value="USD"
                      checked={field.value === "USD"}
                      onChange={() => field.onChange("USD")}
                      className="h-4 w-4 text-brand-600 focus:ring-brand-500"
                    />
                    USD
                  </label>
                  <label className={radioLabelClass}>
                    <input
                      type="radio"
                      value="TZS"
                      checked={field.value === "TZS"}
                      onChange={() => field.onChange("TZS")}
                      className="h-4 w-4 text-brand-600 focus:ring-brand-500"
                    />
                    TZS
                  </label>
                </div>
              </fieldset>
            )}
          />
        </section>

        {/* Section D: Notifications */}
        <section
          className="rounded-lg border bg-white p-6 shadow-sm"
          aria-labelledby="notifications-heading"
        >
          <h2 id="notifications-heading" className="text-lg font-semibold text-gray-900 mb-4">
            {t("notifications")}
          </h2>
          <div className="space-y-4">
            <Controller
              name="emailNotifications"
              control={control}
              render={({ field }) => (
                <label className="flex items-center justify-between cursor-pointer">
                  <span className="text-sm text-gray-700">
                    {t("emailNotifications")}
                  </span>
                  <button
                    type="button"
                    role="switch"
                    aria-checked={field.value}
                    onClick={() => field.onChange(!field.value)}
                    className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-brand-500 focus:ring-offset-2 ${
                      field.value ? "bg-brand-600" : "bg-gray-200"
                    }`}
                  >
                    <span
                      className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                        field.value ? "translate-x-6" : "translate-x-1"
                      }`}
                    />
                  </button>
                </label>
              )}
            />
            <Controller
              name="whatsappNotifications"
              control={control}
              render={({ field }) => (
                <label className="flex items-center justify-between cursor-pointer">
                  <span className="text-sm text-gray-700">
                    {t("whatsappNotifications")}
                  </span>
                  <button
                    type="button"
                    role="switch"
                    aria-checked={field.value}
                    onClick={() => field.onChange(!field.value)}
                    className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-brand-500 focus:ring-offset-2 ${
                      field.value ? "bg-brand-600" : "bg-gray-200"
                    }`}
                  >
                    <span
                      className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                        field.value ? "translate-x-6" : "translate-x-1"
                      }`}
                    />
                  </button>
                </label>
              )}
            />
          </div>
        </section>

        {/* Save button */}
        <div className="flex justify-end">
          <button
            type="submit"
            disabled={!isDirty}
            className="rounded-lg bg-brand-600 px-6 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {tc("save")}
          </button>
        </div>
      </form>
    </div>
  );
}

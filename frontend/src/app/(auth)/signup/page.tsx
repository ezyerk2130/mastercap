"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api, ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import type { ApiResponse, RegisterResponse } from "@/types/api";

const signupSchema = z
  .object({
    full_name: z.string().min(2, "fullNameMin"),
    email: z.string().min(1, "required").email("invalidEmail"),
    password: z.string().min(8, "passwordMin"),
    confirm_password: z.string().min(1, "required"),
    company_name: z.string().min(2, "companyNameMin"),
    phone: z.string().optional(),
  })
  .refine((data) => data.password === data.confirm_password, {
    message: "passwordMismatch",
    path: ["confirm_password"],
  });

type SignupFormValues = z.infer<typeof signupSchema>;

export default function SignupPage() {
  const t = useTranslations("auth");
  const router = useRouter();
  const { setUser } = useAuth();
  const [apiError, setApiError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SignupFormValues>({
    resolver: zodResolver(signupSchema),
    defaultValues: {
      full_name: "",
      email: "",
      password: "",
      confirm_password: "",
      company_name: "",
      phone: "",
    },
  });

  async function onSubmit(values: SignupFormValues) {
    setApiError(null);

    try {
      const response = await api.post<ApiResponse<RegisterResponse>>(
        "/api/v1/auth/register",
        {
          email: values.email,
          password: values.password,
          full_name: values.full_name,
          company_name: values.company_name,
          phone: values.phone || undefined,
        }
      );

      const data = response.data;

      localStorage.setItem("access_token", data.access_token);
      localStorage.setItem("refresh_token", data.refresh_token);
      localStorage.setItem("org_name", data.organization.name);
      setUser(data.user);

      router.push("/overview");
    } catch (error) {
      if (error instanceof ApiError) {
        setApiError(error.message);
      } else {
        setApiError(t("unknownError"));
      }
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-50">
      <div className="w-full max-w-md space-y-8 rounded-xl bg-white p-8 shadow-lg">
        <div className="text-center">
          <h1 className="text-3xl font-bold tracking-tight text-gray-900">
            MasterCap
          </h1>
          <p className="mt-2 text-sm text-gray-600">{t("signUpSubtitle")}</p>
        </div>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5" noValidate>
          {apiError && (
            <div
              role="alert"
              className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700"
            >
              {apiError}
            </div>
          )}

          <div className="space-y-2">
            <label
              htmlFor="full_name"
              className="block text-sm font-medium text-gray-700"
            >
              {t("fullNameLabel")}
            </label>
            <input
              id="full_name"
              type="text"
              autoComplete="name"
              placeholder={t("fullNamePlaceholder")}
              aria-invalid={!!errors.full_name}
              aria-describedby={errors.full_name ? "full_name-error" : undefined}
              className="block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm shadow-sm placeholder:text-gray-400 focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 aria-[invalid=true]:border-red-500"
              {...register("full_name")}
            />
            {errors.full_name && (
              <p id="full_name-error" className="text-xs text-red-600">
                {t(errors.full_name.message as string)}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <label
              htmlFor="email"
              className="block text-sm font-medium text-gray-700"
            >
              {t("emailLabel")}
            </label>
            <input
              id="email"
              type="email"
              autoComplete="email"
              placeholder={t("emailPlaceholder")}
              aria-invalid={!!errors.email}
              aria-describedby={errors.email ? "email-error" : undefined}
              className="block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm shadow-sm placeholder:text-gray-400 focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 aria-[invalid=true]:border-red-500"
              {...register("email")}
            />
            {errors.email && (
              <p id="email-error" className="text-xs text-red-600">
                {t(errors.email.message as string)}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <label
              htmlFor="company_name"
              className="block text-sm font-medium text-gray-700"
            >
              {t("companyNameLabel")}
            </label>
            <input
              id="company_name"
              type="text"
              autoComplete="organization"
              placeholder={t("companyNamePlaceholder")}
              aria-invalid={!!errors.company_name}
              aria-describedby={
                errors.company_name ? "company_name-error" : undefined
              }
              className="block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm shadow-sm placeholder:text-gray-400 focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 aria-[invalid=true]:border-red-500"
              {...register("company_name")}
            />
            {errors.company_name && (
              <p id="company_name-error" className="text-xs text-red-600">
                {t(errors.company_name.message as string)}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <label
              htmlFor="phone"
              className="block text-sm font-medium text-gray-700"
            >
              {t("phoneLabel")}
            </label>
            <input
              id="phone"
              type="tel"
              autoComplete="tel"
              placeholder={t("phonePlaceholder")}
              className="block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm shadow-sm placeholder:text-gray-400 focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
              {...register("phone")}
            />
          </div>

          <div className="space-y-2">
            <label
              htmlFor="password"
              className="block text-sm font-medium text-gray-700"
            >
              {t("passwordLabel")}
            </label>
            <input
              id="password"
              type="password"
              autoComplete="new-password"
              placeholder={t("passwordPlaceholder")}
              aria-invalid={!!errors.password}
              aria-describedby={errors.password ? "password-error" : undefined}
              className="block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm shadow-sm placeholder:text-gray-400 focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 aria-[invalid=true]:border-red-500"
              {...register("password")}
            />
            {errors.password && (
              <p id="password-error" className="text-xs text-red-600">
                {t(errors.password.message as string)}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <label
              htmlFor="confirm_password"
              className="block text-sm font-medium text-gray-700"
            >
              {t("confirmPasswordLabel")}
            </label>
            <input
              id="confirm_password"
              type="password"
              autoComplete="new-password"
              placeholder={t("confirmPasswordPlaceholder")}
              aria-invalid={!!errors.confirm_password}
              aria-describedby={
                errors.confirm_password ? "confirm_password-error" : undefined
              }
              className="block w-full rounded-lg border border-gray-300 px-3 py-2 text-sm shadow-sm placeholder:text-gray-400 focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 aria-[invalid=true]:border-red-500"
              {...register("confirm_password")}
            />
            {errors.confirm_password && (
              <p id="confirm_password-error" className="text-xs text-red-600">
                {t(errors.confirm_password.message as string)}
              </p>
            )}
          </div>

          <button
            type="submit"
            disabled={isSubmitting}
            className="flex w-full items-center justify-center rounded-lg bg-brand-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm transition-colors hover:bg-brand-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-600 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {isSubmitting ? (
              <span className="flex items-center gap-2">
                <svg
                  className="h-4 w-4 animate-spin"
                  xmlns="http://www.w3.org/2000/svg"
                  fill="none"
                  viewBox="0 0 24 24"
                  aria-hidden="true"
                >
                  <circle
                    className="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    strokeWidth="4"
                  />
                  <path
                    className="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                  />
                </svg>
                {t("signingUp")}
              </span>
            ) : (
              t("signUpButton")
            )}
          </button>
        </form>

        <p className="text-center text-sm text-gray-600">
          {t("signInLink")}{" "}
          <Link
            href="/login"
            className="font-medium text-brand-600 hover:text-brand-500"
          >
            {t("signIn")}
          </Link>
        </p>
      </div>
    </div>
  );
}

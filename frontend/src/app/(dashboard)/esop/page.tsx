"use client";

import { useState, useMemo, useCallback } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  useReactTable,
  getCoreRowModel,
  getSortedRowModel,
  getPaginationRowModel,
  flexRender,
  type ColumnDef,
  type SortingState,
} from "@tanstack/react-table";
import { useForm, Controller } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import * as Dialog from "@radix-ui/react-dialog";
import { api } from "@/lib/api";
import { cn, formatNumber, formatDateTZ } from "@/lib/utils";
import { CurrencyDisplay } from "@/components/shared/CurrencyDisplay";
import { StatusBadge } from "@/components/shared/StatusBadge";
import { VestingTimeline } from "@/components/charts/VestingTimeline";
import { EmployeeWealth } from "@/components/charts/EmployeeWealth";
import type {
  ApiResponse,
  ESOPGrant,
  ShareClass,
  Shareholder,
} from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

// ---------------------------------------------------------------------------
// Zod schema for new grant form
// ---------------------------------------------------------------------------

const grantFormSchema = z
  .object({
    employee_id: z.string().min(1, "Required"),
    share_class_id: z.string().min(1, "Required"),
    total_options: z.coerce.number().int().positive("Must be > 0"),
    exercise_price: z.coerce.number().positive("Must be > 0"),
    currency: z.enum(["USD", "TZS"]),
    grant_date: z.string().min(1, "Required"),
    cliff_months: z.coerce.number().int().min(0),
    vesting_months: z.coerce.number().int().min(1),
    expiry_date: z.string().min(1, "Required"),
  })
  .refine((d) => d.cliff_months <= d.vesting_months, {
    message: "Cliff must not exceed vesting period",
    path: ["cliff_months"],
  })
  .refine(
    (d) => {
      if (!d.grant_date || !d.expiry_date) return true;
      return new Date(d.expiry_date) > new Date(d.grant_date);
    },
    {
      message: "Expiry must be after grant date",
      path: ["expiry_date"],
    }
  );

type GrantFormData = z.infer<typeof grantFormSchema>;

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

function TableSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-3">
      <div className="h-10 w-full animate-pulse rounded bg-gray-100" />
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-12 w-full animate-pulse rounded bg-gray-50" />
      ))}
    </div>
  );
}

// ---------------------------------------------------------------------------
// Error panel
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
// New Grant Modal
// ---------------------------------------------------------------------------

function NewGrantModal({
  open,
  onOpenChange,
  orgId,
  shareClasses,
  employees,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  orgId: string;
  shareClasses: ShareClass[];
  employees: Shareholder[];
}) {
  const t = useTranslations("esop");
  const tc = useTranslations("common");
  const queryClient = useQueryClient();

  const {
    register,
    handleSubmit,
    control,
    reset,
    formState: { errors },
  } = useForm<GrantFormData>({
    resolver: zodResolver(grantFormSchema),
    defaultValues: {
      currency: "USD",
      cliff_months: 12,
      vesting_months: 48,
    },
  });

  const mutation = useMutation({
    mutationFn: (data: GrantFormData) =>
      api.post<ApiResponse<ESOPGrant>>(
        `/api/v1/org/${orgId}/esop/grants`,
        data
      ),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["esopGrants", orgId] });
      reset();
      onOpenChange(false);
    },
  });

  const onSubmit = useCallback(
    (data: GrantFormData) => mutation.mutate(data),
    [mutation]
  );

  const labelClass = "block text-sm font-medium text-gray-700 mb-1";
  const inputClass =
    "w-full rounded-md border border-gray-300 px-3 py-2 text-sm shadow-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500";
  const errorClass = "mt-1 text-xs text-red-600";

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-black/40" />
        <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-lg -translate-x-1/2 -translate-y-1/2 rounded-lg bg-white p-6 shadow-xl focus:outline-none">
          <Dialog.Title className="text-lg font-semibold text-gray-900">
            {t("newGrantTitle")}
          </Dialog.Title>

          <form
            onSubmit={handleSubmit(onSubmit)}
            className="mt-4 space-y-4"
          >
            {/* Employee */}
            <div>
              <label className={labelClass}>{t("employee")}</label>
              <Controller
                name="employee_id"
                control={control}
                render={({ field }) => (
                  <select {...field} className={inputClass}>
                    <option value="">{t("employeeName")}</option>
                    {employees.map((e) => (
                      <option key={e.id} value={e.id}>
                        {e.full_name}
                      </option>
                    ))}
                  </select>
                )}
              />
              {errors.employee_id && (
                <p className={errorClass}>{errors.employee_id.message}</p>
              )}
            </div>

            {/* Share Class */}
            <div>
              <label className={labelClass}>{t("shareClass")}</label>
              <Controller
                name="share_class_id"
                control={control}
                render={({ field }) => (
                  <select {...field} className={inputClass}>
                    <option value="">{t("selectShareClass")}</option>
                    {shareClasses.map((sc) => (
                      <option key={sc.id} value={sc.id}>
                        {sc.name}
                      </option>
                    ))}
                  </select>
                )}
              />
              {errors.share_class_id && (
                <p className={errorClass}>{errors.share_class_id.message}</p>
              )}
            </div>

            {/* Total Options + Exercise Price row */}
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>{t("numberOfOptions")}</label>
                <input
                  type="number"
                  {...register("total_options")}
                  className={inputClass}
                />
                {errors.total_options && (
                  <p className={errorClass}>{errors.total_options.message}</p>
                )}
              </div>
              <div>
                <label className={labelClass}>{t("exercisePrice")}</label>
                <input
                  type="number"
                  step="0.01"
                  {...register("exercise_price")}
                  className={inputClass}
                />
                {errors.exercise_price && (
                  <p className={errorClass}>
                    {errors.exercise_price.message}
                  </p>
                )}
              </div>
            </div>

            {/* Currency */}
            <div>
              <label className={labelClass}>{t("currency")}</label>
              <Controller
                name="currency"
                control={control}
                render={({ field }) => (
                  <select {...field} className={inputClass}>
                    <option value="USD">USD</option>
                    <option value="TZS">TZS</option>
                  </select>
                )}
              />
            </div>

            {/* Grant Date + Expiry Date row */}
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>{t("grantDate")}</label>
                <input
                  type="date"
                  {...register("grant_date")}
                  className={inputClass}
                />
                {errors.grant_date && (
                  <p className={errorClass}>{errors.grant_date.message}</p>
                )}
              </div>
              <div>
                <label className={labelClass}>{t("expiryDate")}</label>
                <input
                  type="date"
                  {...register("expiry_date")}
                  className={inputClass}
                />
                {errors.expiry_date && (
                  <p className={errorClass}>{errors.expiry_date.message}</p>
                )}
              </div>
            </div>

            {/* Cliff + Vesting row */}
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>{t("cliffMonths")}</label>
                <input
                  type="number"
                  {...register("cliff_months")}
                  className={inputClass}
                />
                {errors.cliff_months && (
                  <p className={errorClass}>{errors.cliff_months.message}</p>
                )}
              </div>
              <div>
                <label className={labelClass}>{t("vestingMonths")}</label>
                <input
                  type="number"
                  {...register("vesting_months")}
                  className={inputClass}
                />
                {errors.vesting_months && (
                  <p className={errorClass}>
                    {errors.vesting_months.message}
                  </p>
                )}
              </div>
            </div>

            {/* Mutation error */}
            {mutation.isError && (
              <p className="text-sm text-red-600">
                {(mutation.error as Error).message}
              </p>
            )}

            {/* Actions */}
            <div className="flex justify-end gap-3 pt-2">
              <Dialog.Close asChild>
                <button
                  type="button"
                  className="rounded-md border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
                >
                  {tc("cancel")}
                </button>
              </Dialog.Close>
              <button
                type="submit"
                disabled={mutation.isPending}
                className="rounded-md bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50"
              >
                {mutation.isPending ? tc("loading") : t("submit")}
              </button>
            </div>
          </form>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

// ---------------------------------------------------------------------------
// Page
// ---------------------------------------------------------------------------

export default function ESOPPage() {
  const t = useTranslations("esop");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();
  const [modalOpen, setModalOpen] = useState(false);
  const [sorting, setSorting] = useState<SortingState>([]);

  // --- Queries ---

  const grantsQuery = useQuery({
    queryKey: ["esopGrants", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<ESOPGrant[]>>(
        `/api/v1/org/${orgId}/esop/grants`
      ),
  });

  const shareClassesQuery = useQuery({
    queryKey: ["shareClasses", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<ShareClass[]>>(
        `/api/v1/org/${orgId}/share-classes`
      ),
  });

  const shareholdersQuery = useQuery({
    queryKey: ["shareholders", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<Shareholder[]>>(
        `/api/v1/org/${orgId}/shareholders`
      ),
  });

  const grants = grantsQuery.data?.data ?? [];
  const shareClasses = shareClassesQuery.data?.data ?? [];
  const employees = (shareholdersQuery.data?.data ?? []).filter(
    (s) => s.shareholder_type === "individual"
  );

  // --- Summary metrics ---

  const totalGranted = grants.reduce(
    (sum, g) => sum + Number(g.total_options),
    0
  );
  const activeGrants = grants.filter((g) => g.status === "active").length;

  // --- Table columns ---

  const columns = useMemo<ColumnDef<ESOPGrant>[]>(
    () => [
      {
        accessorKey: "employee_name",
        header: t("employee"),
        cell: ({ row }) =>
          row.original.employee_name ||
          row.original.employee_id.slice(0, 8),
      },
      {
        accessorKey: "share_class_name",
        header: t("shareClass"),
        cell: ({ row }) =>
          row.original.share_class_name ||
          row.original.share_class_id.slice(0, 8),
      },
      {
        accessorKey: "total_options",
        header: t("totalOptions"),
        cell: ({ row }) => formatNumber(Number(row.original.total_options)),
      },
      {
        accessorKey: "exercise_price",
        header: t("exercisePrice"),
        cell: ({ row }) => (
          <CurrencyDisplay
            amountUSD={Number(row.original.exercise_price)}
            showBoth={false}
            className="text-sm"
          />
        ),
      },
      {
        accessorKey: "grant_date",
        header: t("grantDate"),
        cell: ({ row }) => formatDateTZ(row.original.grant_date),
      },
      {
        accessorKey: "status",
        header: t("status"),
        cell: ({ row }) => <StatusBadge status={row.original.status} />,
      },
      {
        accessorKey: "expiry_date",
        header: t("expiryDateCol"),
        cell: ({ row }) =>
          row.original.expiry_date
            ? formatDateTZ(row.original.expiry_date)
            : "—",
      },
    ],
    [t]
  );

  const table = useReactTable({
    data: grants,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    initialState: { pagination: { pageSize: 10 } },
  });

  // --- Render ---

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">{t("title")}</h1>
        <button
          type="button"
          onClick={() => setModalOpen(true)}
          className="rounded-md bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700"
        >
          {t("newGrant")}
        </button>
      </div>

      {/* Summary Cards */}
      <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
        {grantsQuery.isPending ? (
          <>
            <MetricCardSkeleton />
            <MetricCardSkeleton />
          </>
        ) : grantsQuery.isError ? (
          <div className="col-span-full">
            <ErrorPanel
              message={tc("errorDescription")}
              onRetry={() => grantsQuery.refetch()}
            />
          </div>
        ) : (
          <>
            <div className="rounded-lg border bg-white p-6 shadow-sm">
              <p className="text-sm text-gray-500">{t("totalGranted")}</p>
              <p className="mt-2 text-3xl font-bold">
                {formatNumber(totalGranted)}
              </p>
            </div>
            <div className="rounded-lg border bg-white p-6 shadow-sm">
              <p className="text-sm text-gray-500">{t("activeGrants")}</p>
              <p className="mt-2 text-3xl font-bold">
                {formatNumber(activeGrants)}
              </p>
            </div>
          </>
        )}
      </div>

      {/* Grants Table */}
      <div className="rounded-lg border bg-white shadow-sm">
        {grantsQuery.isPending ? (
          <div className="p-6">
            <TableSkeleton />
          </div>
        ) : grantsQuery.isError ? (
          <div className="p-6">
            <ErrorPanel
              message={tc("errorDescription")}
              onRetry={() => grantsQuery.refetch()}
            />
          </div>
        ) : grants.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-16 text-center">
            <p className="text-sm text-gray-500">{t("noGrants")}</p>
          </div>
        ) : (
          <>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="border-b bg-gray-50 text-xs uppercase text-gray-500">
                  {table.getHeaderGroups().map((hg) => (
                    <tr key={hg.id}>
                      {hg.headers.map((header) => (
                        <th
                          key={header.id}
                          className="cursor-pointer select-none px-4 py-3 font-medium"
                          onClick={header.column.getToggleSortingHandler()}
                        >
                          <div className="flex items-center gap-1">
                            {flexRender(
                              header.column.columnDef.header,
                              header.getContext()
                            )}
                            {{
                              asc: " \u2191",
                              desc: " \u2193",
                            }[header.column.getIsSorted() as string] ?? null}
                          </div>
                        </th>
                      ))}
                    </tr>
                  ))}
                </thead>
                <tbody className="divide-y">
                  {table.getRowModel().rows.map((row) => (
                    <tr
                      key={row.id}
                      className="hover:bg-gray-50 transition-colors"
                    >
                      {row.getVisibleCells().map((cell) => (
                        <td key={cell.id} className="px-4 py-3">
                          {flexRender(
                            cell.column.columnDef.cell,
                            cell.getContext()
                          )}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Pagination */}
            {table.getPageCount() > 1 && (
              <div className="flex items-center justify-between border-t px-4 py-3 text-sm text-gray-600">
                <span>
                  {tc("previous")} {table.getState().pagination.pageIndex + 1}{" "}
                  / {table.getPageCount()}
                </span>
                <div className="flex gap-2">
                  <button
                    type="button"
                    onClick={() => table.previousPage()}
                    disabled={!table.getCanPreviousPage()}
                    className="rounded border px-3 py-1 text-sm disabled:opacity-40"
                  >
                    {tc("previous")}
                  </button>
                  <button
                    type="button"
                    onClick={() => table.nextPage()}
                    disabled={!table.getCanNextPage()}
                    className="rounded border px-3 py-1 text-sm disabled:opacity-40"
                  >
                    {tc("next")}
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </div>

      {/* Vesting Timeline Chart */}
      {grantsQuery.isPending ? (
        <div className="animate-pulse rounded-lg border bg-white p-6 shadow-sm">
          <div className="mb-4 h-5 w-48 rounded bg-gray-200" />
          <div className="h-[200px] rounded bg-gray-100" />
        </div>
      ) : !grantsQuery.isError && grants.length > 0 ? (
        <VestingTimeline grants={grants} />
      ) : null}

      {/* Employee Wealth Dashboard */}
      {!grantsQuery.isPending && !grantsQuery.isError && grants.length > 0 && (
        <EmployeeWealth grants={grants} currentSharePrice={1.0} />
      )}

      {/* New Grant Modal */}
      <NewGrantModal
        open={modalOpen}
        onOpenChange={setModalOpen}
        orgId={orgId}
        shareClasses={shareClasses}
        employees={employees}
      />
    </div>
  );
}

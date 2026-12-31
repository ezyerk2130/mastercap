"use client";

import { useMemo, useState, useCallback } from "react";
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
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import * as Dialog from "@radix-ui/react-dialog";
import { ArrowUpDown, Download, Plus, ArrowRightLeft, X } from "lucide-react";
import { api } from "@/lib/api";
import { cn, formatNumber } from "@/lib/utils";
import { CurrencyDisplay } from "@/components/shared/CurrencyDisplay";
import { StatusBadge } from "@/components/shared/StatusBadge";
import { CapTableDonut, type DonutSegment } from "@/components/charts/CapTableDonut";
import { DilutionModeler } from "@/components/charts/DilutionModeler";
import type {
  ApiResponse,
  CapTableEntry,
  CapTableResponse,
  ShareClass,
  Shareholder,
} from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

// ---------- Zod Schemas ----------

const issueSharesSchema = z.object({
  to_shareholder_id: z.string().min(1, "Required"),
  share_class_id: z.string().min(1, "Required"),
  quantity: z.coerce.number().int().positive("Must be a positive number"),
  price_per_share: z.coerce.number().nonnegative("Must be non-negative"),
  transaction_date: z.string().min(1, "Required"),
  notes: z.string().optional(),
});

const transferSharesSchema = z.object({
  from_shareholder_id: z.string().min(1, "Required"),
  to_shareholder_id: z.string().min(1, "Required"),
  share_class_id: z.string().min(1, "Required"),
  quantity: z.coerce.number().int().positive("Must be a positive number"),
  price_per_share: z.coerce.number().nonnegative("Must be non-negative"),
  transaction_date: z.string().min(1, "Required"),
  notes: z.string().optional(),
});

type IssueSharesForm = z.infer<typeof issueSharesSchema>;
type TransferSharesForm = z.infer<typeof transferSharesSchema>;

// ---------- Skeleton ----------

function TableSkeleton() {
  return (
    <div className="animate-pulse space-y-3">
      <div className="h-10 rounded bg-gray-200" />
      {Array.from({ length: 5 }).map((_, i) => (
        <div key={i} className="h-12 rounded bg-gray-100" />
      ))}
    </div>
  );
}

function ChartSkeleton() {
  return (
    <div className="flex items-center justify-center py-12">
      <div className="h-64 w-64 animate-pulse rounded-full bg-gray-200" />
    </div>
  );
}

// ---------- Page ----------

export default function CapTablePage() {
  const t = useTranslations("capTable");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();
  const queryClient = useQueryClient();
  const [sorting, setSorting] = useState<SortingState>([]);
  const [issueDialogOpen, setIssueDialogOpen] = useState(false);
  const [transferDialogOpen, setTransferDialogOpen] = useState(false);

  // Fetch cap table
  const {
    data: capTableData,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ["cap-table", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<CapTableResponse>>(
        `/api/v1/org/${orgId}/cap-table`
      ),
  });

  // Fetch shareholders for dropdowns
  const { data: shareholdersData } = useQuery({
    queryKey: ["shareholders", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<Shareholder[]>>(
        `/api/v1/org/${orgId}/shareholders`
      ),
  });

  // Fetch share classes for dropdowns
  const { data: shareClassesData } = useQuery({
    queryKey: ["share-classes", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<ShareClass[]>>(
        `/api/v1/org/${orgId}/share-classes`
      ),
  });

  const entries = capTableData?.data?.entries ?? [];
  const shareholders = shareholdersData?.data ?? [];
  const shareClasses = shareClassesData?.data ?? [];

  // Compute totals and donut data
  const { totalShares, donutData } = useMemo(() => {
    const total = entries.reduce((sum, e) => sum + Number(e.total_shares), 0);
    const byHolder = new Map<string, { name: string; shares: number }>();

    for (const entry of entries) {
      const existing = byHolder.get(entry.shareholder_id);
      const shares = Number(entry.total_shares);
      if (existing) {
        existing.shares += shares;
      } else {
        byHolder.set(entry.shareholder_id, {
          name: entry.full_name,
          shares,
        });
      }
    }

    const donut: DonutSegment[] = Array.from(byHolder.entries()).map(
      ([id, { name, shares }]) => ({
        shareholderId: id,
        name,
        shares,
        percentage: total > 0 ? (shares / total) * 100 : 0,
      })
    );

    donut.sort((a, b) => b.shares - a.shares);

    return { totalShares: total, donutData: donut };
  }, [entries]);

  // Table columns
  const columns = useMemo<ColumnDef<CapTableEntry>[]>(
    () => [
      {
        accessorKey: "full_name",
        header: ({ column }) => (
          <button
            type="button"
            className="flex items-center gap-1 font-semibold"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            {t("shareholder")}
            <ArrowUpDown className="h-3.5 w-3.5" />
          </button>
        ),
        cell: ({ row }) => (
          <div>
            <span className="font-medium text-gray-900">
              {row.original.full_name}
            </span>
            {row.original.is_ubo && (
              <StatusBadge status="UBO" variant="info" className="ml-2" />
            )}
          </div>
        ),
      },
      {
        accessorKey: "shareholder_type",
        header: t("type"),
        cell: ({ getValue }) => (
          <span className="capitalize text-gray-600">
            {getValue<string>()}
          </span>
        ),
      },
      {
        accessorKey: "share_class_name",
        header: ({ column }) => (
          <button
            type="button"
            className="flex items-center gap-1 font-semibold"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            {t("shareClass")}
            <ArrowUpDown className="h-3.5 w-3.5" />
          </button>
        ),
      },
      {
        accessorKey: "total_shares",
        header: ({ column }) => (
          <button
            type="button"
            className="flex items-center gap-1 font-semibold"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            {t("shares")}
            <ArrowUpDown className="h-3.5 w-3.5" />
          </button>
        ),
        cell: ({ getValue }) => (
          <span className="font-mono">
            {formatNumber(Number(getValue<string>()))}
          </span>
        ),
        sortingFn: (a, b) =>
          Number(a.original.total_shares) - Number(b.original.total_shares),
      },
      {
        id: "percentage",
        header: t("percentage"),
        cell: ({ row }) => {
          const shares = Number(row.original.total_shares);
          const pct = totalShares > 0 ? (shares / totalShares) * 100 : 0;
          return <span className="font-mono">{pct.toFixed(2)}%</span>;
        },
        sortingFn: (a, b) =>
          Number(a.original.total_shares) - Number(b.original.total_shares),
      },
      {
        id: "value",
        header: t("value"),
        cell: ({ row }) => {
          const shares = Number(row.original.total_shares);
          const parValue = Number(row.original.par_value || 0);
          const valueUSD = shares * parValue;
          return <CurrencyDisplay amountUSD={valueUSD} />;
        },
      },
    ],
    [t, totalShares]
  );

  const table = useReactTable({
    data: entries,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    initialState: { pagination: { pageSize: 10 } },
  });

  // CSV export
  const exportCSV = useCallback(() => {
    const headers = [
      "Shareholder",
      "Type",
      "Share Class",
      "Shares",
      "%",
      "Par Value",
      "Currency",
    ];
    const rows = entries.map((e) => {
      const pct =
        totalShares > 0
          ? ((Number(e.total_shares) / totalShares) * 100).toFixed(2)
          : "0.00";
      return [
        e.full_name,
        e.shareholder_type,
        e.share_class_name,
        e.total_shares,
        pct,
        e.par_value || "",
        e.currency,
      ];
    });

    const csvContent = [
      headers.join(","),
      ...rows.map((r) => r.map((c) => `"${c}"`).join(",")),
    ].join("\n");

    const blob = new Blob([csvContent], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "cap-table.csv";
    link.click();
    URL.revokeObjectURL(url);
  }, [entries, totalShares]);

  // Mutations
  const issueMutation = useMutation({
    mutationFn: (data: IssueSharesForm) =>
      api.post(`/api/v1/org/${orgId}/transactions`, {
        ...data,
        transaction_type: "issue",
        currency: "USD",
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["cap-table", orgId] });
      setIssueDialogOpen(false);
    },
  });

  const transferMutation = useMutation({
    mutationFn: (data: TransferSharesForm) =>
      api.post(`/api/v1/org/${orgId}/transactions`, {
        ...data,
        transaction_type: "transfer",
        currency: "USD",
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["cap-table", orgId] });
      setTransferDialogOpen(false);
    },
  });

  // Forms
  const issueForm = useForm<IssueSharesForm>({
    resolver: zodResolver(issueSharesSchema),
    defaultValues: {
      transaction_date: new Date().toISOString().split("T")[0],
    },
  });

  const transferForm = useForm<TransferSharesForm>({
    resolver: zodResolver(transferSharesSchema),
    defaultValues: {
      transaction_date: new Date().toISOString().split("T")[0],
    },
  });

  // ---------- Render ----------

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-gray-900">{t("title")}</h1>
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={exportCSV}
            disabled={entries.length === 0}
            className="inline-flex items-center gap-2 rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
          >
            <Download className="h-4 w-4" />
            {t("exportCSV")}
          </button>
          <Dialog.Root open={issueDialogOpen} onOpenChange={setIssueDialogOpen}>
            <Dialog.Trigger asChild>
              <button
                type="button"
                className="inline-flex items-center gap-2 rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700"
              >
                <Plus className="h-4 w-4" />
                {t("issueShares")}
              </button>
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
              <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl bg-white p-6 shadow-xl focus:outline-none">
                <div className="flex items-center justify-between mb-4">
                  <Dialog.Title className="text-lg font-semibold">
                    {t("issueSharesTitle")}
                  </Dialog.Title>
                  <Dialog.Close asChild>
                    <button type="button" className="rounded-lg p-1 text-gray-400 hover:text-gray-600 hover:bg-gray-100" aria-label={tc("close")}>
                      <X className="h-5 w-5" />
                    </button>
                  </Dialog.Close>
                </div>
                <form
                  onSubmit={issueForm.handleSubmit((data) =>
                    issueMutation.mutate(data)
                  )}
                  className="space-y-4"
                >
                  <div>
                    <label htmlFor="issue-to" className="mb-1 block text-sm font-medium text-gray-700">{t("selectShareholder")}</label>
                    <select id="issue-to" {...issueForm.register("to_shareholder_id")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="">{t("selectShareholder")}</option>
                      {shareholders.map((sh) => (
                        <option key={sh.id} value={sh.id}>{sh.full_name}</option>
                      ))}
                    </select>
                    {issueForm.formState.errors.to_shareholder_id && (
                      <p className="mt-1 text-xs text-red-600">{issueForm.formState.errors.to_shareholder_id.message}</p>
                    )}
                  </div>
                  <div>
                    <label htmlFor="issue-class" className="mb-1 block text-sm font-medium text-gray-700">{t("selectShareClass")}</label>
                    <select id="issue-class" {...issueForm.register("share_class_id")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="">{t("selectShareClass")}</option>
                      {shareClasses.map((sc) => (
                        <option key={sc.id} value={sc.id}>{sc.name}</option>
                      ))}
                    </select>
                    {issueForm.formState.errors.share_class_id && (
                      <p className="mt-1 text-xs text-red-600">{issueForm.formState.errors.share_class_id.message}</p>
                    )}
                  </div>
                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <label htmlFor="issue-qty" className="mb-1 block text-sm font-medium text-gray-700">{t("numberOfShares")}</label>
                      <input id="issue-qty" type="number" {...issueForm.register("quantity")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                      {issueForm.formState.errors.quantity && (
                        <p className="mt-1 text-xs text-red-600">{issueForm.formState.errors.quantity.message}</p>
                      )}
                    </div>
                    <div>
                      <label htmlFor="issue-price" className="mb-1 block text-sm font-medium text-gray-700">{t("pricePerShare")}</label>
                      <input id="issue-price" type="number" step="0.01" {...issueForm.register("price_per_share")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                      {issueForm.formState.errors.price_per_share && (
                        <p className="mt-1 text-xs text-red-600">{issueForm.formState.errors.price_per_share.message}</p>
                      )}
                    </div>
                  </div>
                  <div>
                    <label htmlFor="issue-date" className="mb-1 block text-sm font-medium text-gray-700">{t("transactionDate")}</label>
                    <input id="issue-date" type="date" {...issueForm.register("transaction_date")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div>
                    <label htmlFor="issue-notes" className="mb-1 block text-sm font-medium text-gray-700">{t("notes")}</label>
                    <textarea id="issue-notes" rows={2} {...issueForm.register("notes")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div className="flex justify-end gap-3 pt-2">
                    <Dialog.Close asChild>
                      <button type="button" className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50">{tc("cancel")}</button>
                    </Dialog.Close>
                    <button type="submit" disabled={issueMutation.isPending} className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50">
                      {issueMutation.isPending ? tc("loading") : t("submit")}
                    </button>
                  </div>
                </form>
              </Dialog.Content>
            </Dialog.Portal>
          </Dialog.Root>

          <Dialog.Root open={transferDialogOpen} onOpenChange={setTransferDialogOpen}>
            <Dialog.Trigger asChild>
              <button
                type="button"
                className="inline-flex items-center gap-2 rounded-lg border border-brand-600 bg-white px-3 py-2 text-sm font-medium text-brand-600 hover:bg-brand-50"
              >
                <ArrowRightLeft className="h-4 w-4" />
                {t("transferShares")}
              </button>
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
              <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl bg-white p-6 shadow-xl focus:outline-none">
                <div className="flex items-center justify-between mb-4">
                  <Dialog.Title className="text-lg font-semibold">
                    {t("transferSharesTitle")}
                  </Dialog.Title>
                  <Dialog.Close asChild>
                    <button type="button" className="rounded-lg p-1 text-gray-400 hover:text-gray-600 hover:bg-gray-100" aria-label={tc("close")}>
                      <X className="h-5 w-5" />
                    </button>
                  </Dialog.Close>
                </div>
                <form
                  onSubmit={transferForm.handleSubmit((data) =>
                    transferMutation.mutate(data)
                  )}
                  className="space-y-4"
                >
                  <div>
                    <label htmlFor="transfer-from" className="mb-1 block text-sm font-medium text-gray-700">{t("fromShareholder")}</label>
                    <select id="transfer-from" {...transferForm.register("from_shareholder_id")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="">{t("selectShareholder")}</option>
                      {shareholders.map((sh) => (
                        <option key={sh.id} value={sh.id}>{sh.full_name}</option>
                      ))}
                    </select>
                    {transferForm.formState.errors.from_shareholder_id && (
                      <p className="mt-1 text-xs text-red-600">{transferForm.formState.errors.from_shareholder_id.message}</p>
                    )}
                  </div>
                  <div>
                    <label htmlFor="transfer-to" className="mb-1 block text-sm font-medium text-gray-700">{t("toShareholder")}</label>
                    <select id="transfer-to" {...transferForm.register("to_shareholder_id")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="">{t("selectShareholder")}</option>
                      {shareholders.map((sh) => (
                        <option key={sh.id} value={sh.id}>{sh.full_name}</option>
                      ))}
                    </select>
                    {transferForm.formState.errors.to_shareholder_id && (
                      <p className="mt-1 text-xs text-red-600">{transferForm.formState.errors.to_shareholder_id.message}</p>
                    )}
                  </div>
                  <div>
                    <label htmlFor="transfer-class" className="mb-1 block text-sm font-medium text-gray-700">{t("selectShareClass")}</label>
                    <select id="transfer-class" {...transferForm.register("share_class_id")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="">{t("selectShareClass")}</option>
                      {shareClasses.map((sc) => (
                        <option key={sc.id} value={sc.id}>{sc.name}</option>
                      ))}
                    </select>
                    {transferForm.formState.errors.share_class_id && (
                      <p className="mt-1 text-xs text-red-600">{transferForm.formState.errors.share_class_id.message}</p>
                    )}
                  </div>
                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <label htmlFor="transfer-qty" className="mb-1 block text-sm font-medium text-gray-700">{t("numberOfShares")}</label>
                      <input id="transfer-qty" type="number" {...transferForm.register("quantity")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                      {transferForm.formState.errors.quantity && (
                        <p className="mt-1 text-xs text-red-600">{transferForm.formState.errors.quantity.message}</p>
                      )}
                    </div>
                    <div>
                      <label htmlFor="transfer-price" className="mb-1 block text-sm font-medium text-gray-700">{t("pricePerShare")}</label>
                      <input id="transfer-price" type="number" step="0.01" {...transferForm.register("price_per_share")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                    </div>
                  </div>
                  <div>
                    <label htmlFor="transfer-date" className="mb-1 block text-sm font-medium text-gray-700">{t("transactionDate")}</label>
                    <input id="transfer-date" type="date" {...transferForm.register("transaction_date")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div>
                    <label htmlFor="transfer-notes" className="mb-1 block text-sm font-medium text-gray-700">{t("notes")}</label>
                    <textarea id="transfer-notes" rows={2} {...transferForm.register("notes")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div className="flex justify-end gap-3 pt-2">
                    <Dialog.Close asChild>
                      <button type="button" className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50">{tc("cancel")}</button>
                    </Dialog.Close>
                    <button type="submit" disabled={transferMutation.isPending} className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50">
                      {transferMutation.isPending ? tc("loading") : t("submit")}
                    </button>
                  </div>
                </form>
              </Dialog.Content>
            </Dialog.Portal>
          </Dialog.Root>
        </div>
      </div>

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

      {/* Donut chart */}
      {!isError && (
        <div className="rounded-lg border bg-white p-6 shadow-sm">
          <h2 className="mb-4 text-lg font-semibold text-gray-900">
            {t("shareholdingBreakdown")}
          </h2>
          {isLoading ? (
            <ChartSkeleton />
          ) : donutData.length === 0 ? (
            <div className="py-12 text-center text-gray-500">
              <p className="text-sm">{t("noShareholders")}</p>
            </div>
          ) : (
            <CapTableDonut data={donutData} className="max-w-lg mx-auto" />
          )}
        </div>
      )}

      {/* Table */}
      {!isError && (
        <div className="rounded-lg border bg-white shadow-sm">
          <div className="border-b px-6 py-4">
            <h2 className="text-lg font-semibold text-gray-900">
              {t("registerOfMembers")}
            </h2>
          </div>
          {isLoading ? (
            <div className="p-6">
              <TableSkeleton />
            </div>
          ) : entries.length === 0 ? (
            <div className="p-12 text-center text-gray-500">
              <p className="text-sm">{t("noShareholders")}</p>
            </div>
          ) : (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    {table.getHeaderGroups().map((hg) => (
                      <tr key={hg.id} className="border-b bg-gray-50">
                        {hg.headers.map((header) => (
                          <th
                            key={header.id}
                            className="px-6 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500"
                          >
                            {header.isPlaceholder
                              ? null
                              : flexRender(
                                  header.column.columnDef.header,
                                  header.getContext()
                                )}
                          </th>
                        ))}
                      </tr>
                    ))}
                  </thead>
                  <tbody className="divide-y divide-gray-100">
                    {table.getRowModel().rows.map((row) => (
                      <tr
                        key={row.id}
                        className="hover:bg-gray-50 transition-colors"
                      >
                        {row.getVisibleCells().map((cell) => (
                          <td key={cell.id} className="px-6 py-3.5">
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
              <div className="flex items-center justify-between border-t px-6 py-3">
                <div className="text-sm text-gray-500">
                  {t("page")} {table.getState().pagination.pageIndex + 1}{" "}
                  {t("of")} {table.getPageCount()}
                </div>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => table.previousPage()}
                    disabled={!table.getCanPreviousPage()}
                    className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {tc("previous")}
                  </button>
                  <button
                    type="button"
                    onClick={() => table.nextPage()}
                    disabled={!table.getCanNextPage()}
                    className="rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {tc("next")}
                  </button>
                </div>
              </div>
            </>
          )}
        </div>
      )}

      {/* Scenario Modeler */}
      {!isError && !isLoading && entries.length > 0 && (
        <DilutionModeler entries={entries} />
      )}
    </div>
  );
}

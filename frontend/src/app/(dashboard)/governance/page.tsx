"use client";

import { useState, useCallback } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import * as Dialog from "@radix-ui/react-dialog";
import { UserPlus, Users, ScrollText, X, ChevronRight } from "lucide-react";
import { api } from "@/lib/api";
import { cn, formatDateTZ } from "@/lib/utils";
import { StatusBadge } from "@/components/shared/StatusBadge";
import {
  GovernanceTree,
  type GovernanceTreeData,
} from "@/components/charts/GovernanceTree";
import type {
  ApiResponse,
  Director,
  BoardCommittee,
  BoardResolution,
  Shareholder,
} from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

// ---------- Schemas ----------

const addDirectorSchema = z.object({
  full_name: z.string().min(1, "Required"),
  director_type: z.enum(["executive", "non-executive", "independent"]),
  appointed_date: z.string().min(1, "Required"),
  nationality: z.string().optional(),
  is_chairman: z.coerce.boolean(),
});

const createCommitteeSchema = z.object({
  name: z.string().min(1, "Required"),
});

const newResolutionSchema = z.object({
  resolution_type: z.enum(["ordinary", "special", "written"]),
  title: z.string().min(1, "Required"),
  body_en: z.string().optional(),
});

type AddDirectorForm = z.infer<typeof addDirectorSchema>;
type CreateCommitteeForm = z.infer<typeof createCommitteeSchema>;
type NewResolutionForm = z.infer<typeof newResolutionSchema>;

// ---------- Skeleton ----------

function TreeSkeleton() {
  return (
    <div className="flex items-center justify-center py-16">
      <div className="space-y-4 animate-pulse">
        <div className="mx-auto h-16 w-32 rounded-lg bg-gray-200" />
        <div className="flex gap-4 justify-center">
          <div className="h-16 w-28 rounded-lg bg-gray-200" />
          <div className="h-16 w-28 rounded-lg bg-gray-200" />
          <div className="h-16 w-28 rounded-lg bg-gray-200" />
        </div>
        <div className="flex gap-4 justify-center">
          <div className="h-14 w-36 rounded-lg bg-gray-200" />
          <div className="h-14 w-36 rounded-lg bg-gray-200" />
        </div>
      </div>
    </div>
  );
}

// ---------- Slide-over panel ----------

interface SlideOverProps {
  open: boolean;
  onClose: () => void;
  nodeType: string;
  entityId: string;
  directors: Director[];
  committees: BoardCommittee[];
  shareholders: Shareholder[];
}

function SlideOver({
  open,
  onClose,
  nodeType,
  entityId,
  directors,
  committees,
  shareholders,
}: SlideOverProps) {
  const t = useTranslations("governance");

  let content: React.ReactNode = null;

  if (nodeType === "director") {
    const director = directors.find((d) => d.id === entityId);
    if (director) {
      content = (
        <div className="space-y-4">
          <h3 className="text-lg font-semibold text-gray-900">
            {director.full_name}
          </h3>
          <div className="space-y-2 text-sm">
            <div className="flex justify-between">
              <span className="text-gray-500">{t("directorType")}</span>
              <StatusBadge status={director.director_type.replace("-", " ")} />
            </div>
            <div className="flex justify-between">
              <span className="text-gray-500">{t("appointed")}</span>
              <span>{formatDateTZ(director.appointed_date)}</span>
            </div>
            {director.nationality && (
              <div className="flex justify-between">
                <span className="text-gray-500">{t("nationality")}</span>
                <span>{director.nationality}</span>
              </div>
            )}
            {director.is_chairman && (
              <div className="flex justify-between">
                <span className="text-gray-500">{t("isChairman")}</span>
                <StatusBadge status={t("chairman")} variant="success" />
              </div>
            )}
            {director.resigned_date && (
              <div className="flex justify-between">
                <span className="text-gray-500">{t("resigned")}</span>
                <span>{formatDateTZ(director.resigned_date)}</span>
              </div>
            )}
          </div>
        </div>
      );
    }
  } else if (nodeType === "committee") {
    const committee = committees.find((c) => c.id === entityId);
    if (committee) {
      content = (
        <div className="space-y-4">
          <h3 className="text-lg font-semibold text-gray-900">
            {committee.name}
          </h3>
          <div>
            <h4 className="text-sm font-medium text-gray-700 mb-2">
              {t("members")}
            </h4>
            <div className="space-y-2">
              {committee.members.map((m) => (
                <div
                  key={m.director_id}
                  className="flex items-center justify-between rounded-lg border px-3 py-2 text-sm"
                >
                  <span>{m.full_name}</span>
                  <span className="text-gray-500 capitalize">{m.role}</span>
                </div>
              ))}
              {committee.members.length === 0 && (
                <p className="text-sm text-gray-500">{t("noDirectors")}</p>
              )}
            </div>
          </div>
        </div>
      );
    }
  } else if (nodeType === "shareholder") {
    const sh = shareholders.find((s) => s.id === entityId);
    if (sh) {
      content = (
        <div className="space-y-4">
          <h3 className="text-lg font-semibold text-gray-900">
            {sh.full_name}
          </h3>
          <div className="space-y-2 text-sm">
            <div className="flex justify-between">
              <span className="text-gray-500">{t("directorType")}</span>
              <span className="capitalize">{sh.shareholder_type}</span>
            </div>
            {sh.nationality && (
              <div className="flex justify-between">
                <span className="text-gray-500">{t("nationality")}</span>
                <span>{sh.nationality}</span>
              </div>
            )}
            {sh.is_ubo && (
              <StatusBadge status="UBO" variant="info" />
            )}
          </div>
        </div>
      );
    }
  }

  return (
    <div
      className={cn(
        "fixed inset-y-0 right-0 z-50 w-96 transform border-l bg-white shadow-xl transition-transform duration-300",
        open ? "translate-x-0" : "translate-x-full"
      )}
    >
      <div className="flex h-full flex-col">
        <div className="flex items-center justify-between border-b px-6 py-4">
          <h2 className="text-sm font-semibold text-gray-900">
            {t("entityDetails")}
          </h2>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600"
            aria-label={t("close")}
          >
            <X className="h-5 w-5" />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto p-6">
          {content || (
            <p className="text-sm text-gray-500">{t("noDirectors")}</p>
          )}
        </div>
      </div>
    </div>
  );
}

// ---------- Page ----------

export default function GovernancePage() {
  const t = useTranslations("governance");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();
  const queryClient = useQueryClient();

  const [addDirectorOpen, setAddDirectorOpen] = useState(false);
  const [createCommitteeOpen, setCreateCommitteeOpen] = useState(false);
  const [newResolutionOpen, setNewResolutionOpen] = useState(false);
  const [slideOver, setSlideOver] = useState<{
    open: boolean;
    nodeType: string;
    entityId: string;
  }>({ open: false, nodeType: "", entityId: "" });

  // Fetch governance tree
  const {
    data: treeData,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ["governance-tree", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<GovernanceTreeData>>(
        `/api/v1/org/${orgId}/governance/tree`
      ),
  });

  // Fetch resolutions separately
  const { data: resolutionsData } = useQuery({
    queryKey: ["resolutions", orgId],
    enabled: Boolean(orgId),
    queryFn: () =>
      api.get<ApiResponse<BoardResolution[]>>(
        `/api/v1/org/${orgId}/governance/resolutions`
      ),
  });

  const tree = treeData?.data ?? {
    shareholders: [],
    directors: [],
    committees: [],
  };
  const resolutions = resolutionsData?.data ?? [];

  const handleNodeClick = useCallback((nodeType: string, entityId: string) => {
    setSlideOver({ open: true, nodeType, entityId });
  }, []);

  // Mutations
  const addDirectorMutation = useMutation({
    mutationFn: (data: AddDirectorForm) =>
      api.post(`/api/v1/org/${orgId}/governance/directors`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["governance-tree", orgId] });
      setAddDirectorOpen(false);
    },
  });

  const createCommitteeMutation = useMutation({
    mutationFn: (data: CreateCommitteeForm) =>
      api.post(`/api/v1/org/${orgId}/governance/committees`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["governance-tree", orgId] });
      setCreateCommitteeOpen(false);
    },
  });

  const newResolutionMutation = useMutation({
    mutationFn: (data: NewResolutionForm) =>
      api.post(`/api/v1/org/${orgId}/governance/resolutions`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["resolutions", orgId] });
      setNewResolutionOpen(false);
    },
  });

  // Forms
  const directorForm = useForm<AddDirectorForm>({
    resolver: zodResolver(addDirectorSchema),
    defaultValues: {
      director_type: "executive",
      is_chairman: false,
      appointed_date: new Date().toISOString().split("T")[0],
    },
  });

  const committeeForm = useForm<CreateCommitteeForm>({
    resolver: zodResolver(createCommitteeSchema),
  });

  const resolutionForm = useForm<NewResolutionForm>({
    resolver: zodResolver(newResolutionSchema),
    defaultValues: { resolution_type: "ordinary" },
  });

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-gray-900">{t("title")}</h1>
        <div className="flex items-center gap-3">
          {/* Add Director Dialog */}
          <Dialog.Root open={addDirectorOpen} onOpenChange={setAddDirectorOpen}>
            <Dialog.Trigger asChild>
              <button
                type="button"
                className="inline-flex items-center gap-2 rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700"
              >
                <UserPlus className="h-4 w-4" />
                {t("addDirector")}
              </button>
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
              <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl bg-white p-6 shadow-xl focus:outline-none">
                <div className="flex items-center justify-between mb-4">
                  <Dialog.Title className="text-lg font-semibold">
                    {t("addDirectorTitle")}
                  </Dialog.Title>
                  <Dialog.Close asChild>
                    <button type="button" className="rounded-lg p-1 text-gray-400 hover:text-gray-600 hover:bg-gray-100" aria-label={tc("close")}>
                      <X className="h-5 w-5" />
                    </button>
                  </Dialog.Close>
                </div>
                <form
                  onSubmit={directorForm.handleSubmit((data) =>
                    addDirectorMutation.mutate(data)
                  )}
                  className="space-y-4"
                >
                  <div>
                    <label htmlFor="dir-name" className="mb-1 block text-sm font-medium text-gray-700">{t("fullName")}</label>
                    <input id="dir-name" type="text" {...directorForm.register("full_name")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                    {directorForm.formState.errors.full_name && (
                      <p className="mt-1 text-xs text-red-600">{directorForm.formState.errors.full_name.message}</p>
                    )}
                  </div>
                  <div>
                    <label htmlFor="dir-type" className="mb-1 block text-sm font-medium text-gray-700">{t("directorType")}</label>
                    <select id="dir-type" {...directorForm.register("director_type")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="executive">{t("executive")}</option>
                      <option value="non-executive">{t("nonExecutive")}</option>
                      <option value="independent">{t("independent")}</option>
                    </select>
                  </div>
                  <div>
                    <label htmlFor="dir-date" className="mb-1 block text-sm font-medium text-gray-700">{t("appointedDate")}</label>
                    <input id="dir-date" type="date" {...directorForm.register("appointed_date")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div>
                    <label htmlFor="dir-nat" className="mb-1 block text-sm font-medium text-gray-700">{t("nationality")}</label>
                    <input id="dir-nat" type="text" {...directorForm.register("nationality")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div className="flex items-center gap-2">
                    <input id="dir-chairman" type="checkbox" {...directorForm.register("is_chairman")} className="h-4 w-4 rounded border-gray-300 text-brand-600 focus:ring-brand-500" />
                    <label htmlFor="dir-chairman" className="text-sm font-medium text-gray-700">{t("isChairman")}</label>
                  </div>
                  <div className="flex justify-end gap-3 pt-2">
                    <Dialog.Close asChild>
                      <button type="button" className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50">{tc("cancel")}</button>
                    </Dialog.Close>
                    <button type="submit" disabled={addDirectorMutation.isPending} className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50">
                      {addDirectorMutation.isPending ? tc("loading") : t("submit")}
                    </button>
                  </div>
                </form>
              </Dialog.Content>
            </Dialog.Portal>
          </Dialog.Root>

          {/* Create Committee Dialog */}
          <Dialog.Root open={createCommitteeOpen} onOpenChange={setCreateCommitteeOpen}>
            <Dialog.Trigger asChild>
              <button
                type="button"
                className="inline-flex items-center gap-2 rounded-lg border border-brand-600 bg-white px-3 py-2 text-sm font-medium text-brand-600 hover:bg-brand-50"
              >
                <Users className="h-4 w-4" />
                {t("createCommittee")}
              </button>
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
              <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl bg-white p-6 shadow-xl focus:outline-none">
                <div className="flex items-center justify-between mb-4">
                  <Dialog.Title className="text-lg font-semibold">
                    {t("createCommitteeTitle")}
                  </Dialog.Title>
                  <Dialog.Close asChild>
                    <button type="button" className="rounded-lg p-1 text-gray-400 hover:text-gray-600 hover:bg-gray-100" aria-label={tc("close")}>
                      <X className="h-5 w-5" />
                    </button>
                  </Dialog.Close>
                </div>
                <form
                  onSubmit={committeeForm.handleSubmit((data) =>
                    createCommitteeMutation.mutate(data)
                  )}
                  className="space-y-4"
                >
                  <div>
                    <label htmlFor="comm-name" className="mb-1 block text-sm font-medium text-gray-700">{t("committeeName")}</label>
                    <input id="comm-name" type="text" {...committeeForm.register("name")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                    {committeeForm.formState.errors.name && (
                      <p className="mt-1 text-xs text-red-600">{committeeForm.formState.errors.name.message}</p>
                    )}
                  </div>
                  <div className="flex justify-end gap-3 pt-2">
                    <Dialog.Close asChild>
                      <button type="button" className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50">{tc("cancel")}</button>
                    </Dialog.Close>
                    <button type="submit" disabled={createCommitteeMutation.isPending} className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50">
                      {createCommitteeMutation.isPending ? tc("loading") : t("submit")}
                    </button>
                  </div>
                </form>
              </Dialog.Content>
            </Dialog.Portal>
          </Dialog.Root>

          {/* New Resolution Dialog */}
          <Dialog.Root open={newResolutionOpen} onOpenChange={setNewResolutionOpen}>
            <Dialog.Trigger asChild>
              <button
                type="button"
                className="inline-flex items-center gap-2 rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
              >
                <ScrollText className="h-4 w-4" />
                {t("newResolution")}
              </button>
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
              <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl bg-white p-6 shadow-xl focus:outline-none">
                <div className="flex items-center justify-between mb-4">
                  <Dialog.Title className="text-lg font-semibold">
                    {t("newResolutionTitle")}
                  </Dialog.Title>
                  <Dialog.Close asChild>
                    <button type="button" className="rounded-lg p-1 text-gray-400 hover:text-gray-600 hover:bg-gray-100" aria-label={tc("close")}>
                      <X className="h-5 w-5" />
                    </button>
                  </Dialog.Close>
                </div>
                <form
                  onSubmit={resolutionForm.handleSubmit((data) =>
                    newResolutionMutation.mutate(data)
                  )}
                  className="space-y-4"
                >
                  <div>
                    <label htmlFor="res-type" className="mb-1 block text-sm font-medium text-gray-700">{t("resolutionType")}</label>
                    <select id="res-type" {...resolutionForm.register("resolution_type")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500">
                      <option value="ordinary">{t("ordinary")}</option>
                      <option value="special">{t("special")}</option>
                      <option value="written">{t("written")}</option>
                    </select>
                  </div>
                  <div>
                    <label htmlFor="res-title" className="mb-1 block text-sm font-medium text-gray-700">{t("resolutionTitle")}</label>
                    <input id="res-title" type="text" {...resolutionForm.register("title")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                    {resolutionForm.formState.errors.title && (
                      <p className="mt-1 text-xs text-red-600">{resolutionForm.formState.errors.title.message}</p>
                    )}
                  </div>
                  <div>
                    <label htmlFor="res-body" className="mb-1 block text-sm font-medium text-gray-700">{t("resolutionBody")}</label>
                    <textarea id="res-body" rows={4} {...resolutionForm.register("body_en")} className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500" />
                  </div>
                  <div className="flex justify-end gap-3 pt-2">
                    <Dialog.Close asChild>
                      <button type="button" className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50">{tc("cancel")}</button>
                    </Dialog.Close>
                    <button type="submit" disabled={newResolutionMutation.isPending} className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50">
                      {newResolutionMutation.isPending ? tc("loading") : t("submit")}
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

      {/* Governance tree */}
      {!isError && (
        <div className="rounded-lg border bg-white shadow-sm">
          <div className="border-b px-6 py-4">
            <h2 className="text-lg font-semibold text-gray-900">
              {t("governanceStructure")}
            </h2>
          </div>
          {isLoading ? (
            <TreeSkeleton />
          ) : tree.directors.length === 0 &&
            tree.shareholders.length === 0 &&
            tree.committees.length === 0 ? (
            <div className="p-12 text-center text-gray-500">
              <Users className="mx-auto h-12 w-12 text-gray-300 mb-3" />
              <p className="text-sm">{tc("emptyState")}</p>
              <p className="text-xs text-gray-400 mt-1">{tc("emptyStateDescription")}</p>
            </div>
          ) : (
            <GovernanceTree
              data={tree}
              onNodeClick={handleNodeClick}
            />
          )}
        </div>
      )}

      {/* Resolutions list */}
      <div className="rounded-lg border bg-white shadow-sm">
        <div className="border-b px-6 py-4">
          <h2 className="text-lg font-semibold text-gray-900">
            {t("resolutions")}
          </h2>
        </div>
        {resolutions.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            <p className="text-sm">{t("noResolutions")}</p>
          </div>
        ) : (
          <div className="divide-y">
            {resolutions.map((res) => (
              <div
                key={res.id}
                className="flex items-center justify-between px-6 py-3 hover:bg-gray-50 transition-colors"
              >
                <div className="flex items-center gap-3">
                  <ScrollText className="h-4 w-4 text-gray-400" />
                  <div>
                    <p className="text-sm font-medium text-gray-900">
                      {res.title}
                    </p>
                    <p className="text-xs text-gray-500 capitalize">
                      {res.resolution_type}
                      {res.passed_date && ` - ${formatDateTZ(res.passed_date)}`}
                    </p>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <StatusBadge status={res.status} />
                  <ChevronRight className="h-4 w-4 text-gray-400" />
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Slide-over panel */}
      {slideOver.open && (
        <div
          className="fixed inset-0 z-40 bg-black/20"
          onClick={() =>
            setSlideOver({ open: false, nodeType: "", entityId: "" })
          }
          onKeyDown={(e) => {
            if (e.key === "Escape")
              setSlideOver({ open: false, nodeType: "", entityId: "" });
          }}
          role="button"
          tabIndex={-1}
        />
      )}
      <SlideOver
        open={slideOver.open}
        onClose={() =>
          setSlideOver({ open: false, nodeType: "", entityId: "" })
        }
        nodeType={slideOver.nodeType}
        entityId={slideOver.entityId}
        directors={tree.directors}
        committees={tree.committees}
        shareholders={tree.shareholders}
      />
    </div>
  );
}

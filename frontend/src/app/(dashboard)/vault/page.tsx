"use client";

import { useState, useMemo, useEffect } from "react";
import { useTranslations } from "next-intl";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import * as Tabs from "@radix-ui/react-tabs";
import * as Dialog from "@radix-ui/react-dialog";
import { Upload, Search, FolderOpen, X } from "lucide-react";
import { api } from "@/lib/api";
import { cn } from "@/lib/utils";
import { DocumentCard } from "@/components/vault/DocumentCard";
import { DocumentUploader } from "@/components/vault/DocumentUploader";
import type { ApiResponse, Document } from "@/types/api";
import { useOrganization } from "@/hooks/useOrganization";

interface SearchHit {
  document_id: string;
  title: string;
  document_type: string;
  highlights: string[];
  score: number;
}

interface SearchResult {
  hits: SearchHit[];
  found: number;
  page: number;
  total_pages: number;
}

function useDebounce<T>(value: T, delay: number): T {
  const [debouncedValue, setDebouncedValue] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedValue(value), delay);
    return () => clearTimeout(timer);
  }, [value, delay]);

  return debouncedValue;
}

const TABS = [
  { key: "all", typeFilter: null },
  { key: "statutory", typeFilter: "statutory" },
  { key: "resolutions", typeFilter: "resolution" },
  { key: "shareCerts", typeFilter: "share_cert" },
  { key: "licenses", typeFilter: "license" },
  { key: "tax", typeFilter: "tax" },
] as const;

function CardSkeleton() {
  return (
    <div className="animate-pulse rounded-lg border bg-white p-4">
      <div className="flex items-start gap-3">
        <div className="h-10 w-10 rounded-lg bg-gray-200" />
        <div className="flex-1 space-y-2">
          <div className="h-4 w-3/4 rounded bg-gray-200" />
          <div className="h-3 w-1/2 rounded bg-gray-200" />
        </div>
      </div>
      <div className="mt-3 flex justify-between">
        <div className="h-3 w-16 rounded bg-gray-200" />
        <div className="h-3 w-20 rounded bg-gray-200" />
      </div>
    </div>
  );
}

export default function VaultPage() {
  const t = useTranslations("vault");
  const tc = useTranslations("common");
  const { orgId } = useOrganization();
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState("all");
  const [searchQuery, setSearchQuery] = useState("");
  const [uploadOpen, setUploadOpen] = useState(false);

  const debouncedQuery = useDebounce(searchQuery.trim(), 300);
  const isSearching = debouncedQuery.length > 0;

  // Regular documents query (used when not searching)
  const {
    data: documentsData,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ["vault-documents", orgId],
    queryFn: () =>
      api.get<ApiResponse<Document[]>>(
        `/api/v1/org/${orgId}/vault/documents`
      ),
    enabled: Boolean(orgId) && !isSearching,
  });

  // Search query (used when search input has text)
  const {
    data: searchData,
    isLoading: isSearchLoading,
    isError: isSearchError,
  } = useQuery({
    queryKey: ["vault-search", orgId, debouncedQuery],
    queryFn: () =>
      api.get<ApiResponse<SearchResult>>(
        `/api/v1/org/${orgId}/vault/search`,
        { q: debouncedQuery }
      ),
    enabled: Boolean(orgId) && isSearching,
  });

  const documents = documentsData?.data ?? [];
  const searchResult = searchData?.data ?? null;

  const filteredDocuments = useMemo(() => {
    if (isSearching) {
      return []; // When searching, we use searchResult instead
    }

    const tab = TABS.find((tb) => tb.key === activeTab);
    let filtered = documents;

    if (tab?.typeFilter) {
      filtered = filtered.filter(
        (d) => d.document_type === tab.typeFilter
      );
    }

    return filtered;
  }, [documents, activeTab, isSearching]);

  const handleDocumentClick = (doc: Document) => {
    const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";
    window.open(`${apiUrl}${doc.file_path}`, "_blank");
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold text-gray-900">{t("title")}</h1>
        <Dialog.Root open={uploadOpen} onOpenChange={setUploadOpen}>
          <Dialog.Trigger asChild>
            <button
              type="button"
              className="inline-flex items-center gap-2 rounded-lg bg-brand-600 px-3 py-2 text-sm font-medium text-white hover:bg-brand-700"
            >
              <Upload className="h-4 w-4" />
              {t("upload")}
            </button>
          </Dialog.Trigger>
          <Dialog.Portal>
            <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
            <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-lg -translate-x-1/2 -translate-y-1/2 rounded-xl bg-white p-6 shadow-xl focus:outline-none">
              <Dialog.Title className="sr-only">{t("uploadTitle")}</Dialog.Title>
              <DocumentUploader
                orgId={orgId}
                onUploadComplete={() => {
                  queryClient.invalidateQueries({
                    queryKey: ["vault-documents", orgId],
                  });
                }}
                onClose={() => setUploadOpen(false)}
              />
            </Dialog.Content>
          </Dialog.Portal>
        </Dialog.Root>
      </div>

      {/* Search bar */}
      <div className="relative">
        <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
        <input
          type="text"
          placeholder={t("search")}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full rounded-lg border border-gray-300 py-2 pl-10 pr-4 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
        />
      </div>

      {/* Error state */}
      {(isError || isSearchError) && (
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

      {/* Search results */}
      {isSearching && !isSearchError && (
        <div className="mt-4">
          {isSearchLoading ? (
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {Array.from({ length: 6 }).map((_, i) => (
                <CardSkeleton key={i} />
              ))}
            </div>
          ) : searchResult && searchResult.hits.length > 0 ? (
            <>
              <p className="mb-3 text-sm text-gray-500">
                {searchResult.found} result{searchResult.found !== 1 ? "s" : ""} found
              </p>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {searchResult.hits.map((hit) => (
                  <div
                    key={hit.document_id}
                    className="cursor-pointer rounded-lg border bg-white p-4 transition-shadow hover:shadow-md"
                  >
                    <div className="flex items-start gap-3">
                      <div className="flex-1">
                        <h3 className="text-sm font-medium text-gray-900">
                          {hit.title}
                        </h3>
                        <p className="mt-1 text-xs text-gray-500">
                          {hit.document_type}
                        </p>
                      </div>
                    </div>
                    {hit.highlights.length > 0 && (
                      <div className="mt-2 space-y-1">
                        {hit.highlights.map((hl, idx) => (
                          <p
                            key={idx}
                            className="text-xs text-gray-600 line-clamp-2"
                            dangerouslySetInnerHTML={{ __html: hl }}
                          />
                        ))}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </>
          ) : (
            <div className="rounded-lg border bg-white p-12 text-center">
              <Search className="mx-auto h-12 w-12 text-gray-300 mb-3" />
              <p className="text-sm text-gray-500">No results found for &quot;{debouncedQuery}&quot;</p>
            </div>
          )}
        </div>
      )}

      {/* Tabs + Document grid (shown when not searching) */}
      {!isSearching && !isError && (
        <Tabs.Root value={activeTab} onValueChange={setActiveTab}>
          <Tabs.List className="flex gap-1 overflow-x-auto rounded-lg bg-gray-100 p-1">
            {TABS.map((tab) => (
              <Tabs.Trigger
                key={tab.key}
                value={tab.key}
                className={cn(
                  "whitespace-nowrap rounded-md px-3 py-1.5 text-sm font-medium transition-colors",
                  activeTab === tab.key
                    ? "bg-white text-gray-900 shadow-sm"
                    : "text-gray-600 hover:text-gray-900"
                )}
              >
                {t(tab.key)}
              </Tabs.Trigger>
            ))}
          </Tabs.List>

          <div className="mt-4">
            {isLoading ? (
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {Array.from({ length: 6 }).map((_, i) => (
                  <CardSkeleton key={i} />
                ))}
              </div>
            ) : filteredDocuments.length === 0 ? (
              <div className="rounded-lg border bg-white p-12 text-center">
                <FolderOpen className="mx-auto h-12 w-12 text-gray-300 mb-3" />
                <p className="text-sm text-gray-500">{t("noDocuments")}</p>
              </div>
            ) : (
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {filteredDocuments.map((doc) => (
                  <DocumentCard
                    key={doc.id}
                    document={doc}
                    onClick={() => handleDocumentClick(doc)}
                  />
                ))}
              </div>
            )}
          </div>
        </Tabs.Root>
      )}
    </div>
  );
}

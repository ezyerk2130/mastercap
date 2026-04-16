"use client";

import { useTranslations } from "next-intl";
import { FileText, Download, AlertTriangle } from "lucide-react";
import { cn, formatDateTZ } from "@/lib/utils";
import { StatusBadge } from "@/components/shared/StatusBadge";
import type { Document } from "@/types/api";

interface DocumentCardProps {
  document: Document;
  onClick?: () => void;
  className?: string;
}

function formatFileSize(bytes?: number): string {
  if (!bytes) return "N/A";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function getDaysUntilExpiry(expiresAt?: string): number | null {
  if (!expiresAt) return null;
  const now = new Date();
  const expiry = new Date(expiresAt);
  const diffMs = expiry.getTime() - now.getTime();
  return Math.ceil(diffMs / (1000 * 60 * 60 * 24));
}

const TYPE_ICON_COLORS: Record<string, string> = {
  statutory: "bg-blue-100 text-blue-600",
  resolution: "bg-purple-100 text-purple-600",
  share_cert: "bg-emerald-100 text-emerald-600",
  license: "bg-amber-100 text-amber-600",
  tax: "bg-red-100 text-red-600",
};

export function DocumentCard({ document, onClick, className }: DocumentCardProps) {
  const t = useTranslations("vault");
  const daysUntilExpiry = getDaysUntilExpiry(document.expires_at);
  const isExpiringSoon = daysUntilExpiry !== null && daysUntilExpiry <= 30 && daysUntilExpiry > 0;
  const isExpired = daysUntilExpiry !== null && daysUntilExpiry <= 0;
  const iconColor =
    TYPE_ICON_COLORS[document.document_type] || "bg-gray-100 text-gray-600";

  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        "group flex w-full flex-col rounded-lg border bg-white p-4 shadow-sm text-left transition-all hover:shadow-md hover:border-brand-300 focus:outline-none focus:ring-2 focus:ring-brand-500 focus:ring-offset-2",
        (isExpiringSoon || isExpired) && "border-red-200",
        className
      )}
    >
      <div className="flex items-start gap-3">
        <div className={cn("rounded-lg p-2.5", iconColor)}>
          <FileText className="h-5 w-5" />
        </div>
        <div className="flex-1 min-w-0">
          <h4 className="truncate font-medium text-gray-900 text-sm group-hover:text-brand-600">
            {document.title}
          </h4>
          <div className="mt-1 flex items-center gap-2">
            <StatusBadge
              status={document.document_type.replace(/_/g, " ")}
              variant="info"
              className="text-[10px]"
            />
            {document.is_stamped && (
              <StatusBadge status="Stamped" variant="success" className="text-[10px]" />
            )}
          </div>
        </div>
        <Download className="h-4 w-4 text-gray-400 opacity-0 group-hover:opacity-100 transition-opacity flex-shrink-0" />
      </div>

      <div className="mt-3 flex items-center justify-between text-xs text-gray-500">
        <span>{formatFileSize(document.file_size_bytes)}</span>
        {document.expires_at && (
          <span>{formatDateTZ(document.expires_at)}</span>
        )}
      </div>

      {(isExpiringSoon || isExpired) && (
        <div
          className={cn(
            "mt-2 flex items-center gap-1.5 rounded-md px-2 py-1 text-xs font-medium",
            isExpired
              ? "bg-red-50 text-red-700"
              : "bg-amber-50 text-amber-700"
          )}
        >
          <AlertTriangle className="h-3 w-3" />
          {isExpired
            ? t("expired")
            : t("expiresIn", { days: daysUntilExpiry })}
        </div>
      )}
    </button>
  );
}

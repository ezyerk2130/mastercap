"use client";

import { useCallback, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

// ---------- Types ----------

interface SideBySideViewerProps {
  documentUrl: string;
  ocrText: string;
  title: string;
  className?: string;
}

// ---------- Component ----------

export function SideBySideViewer({
  documentUrl,
  ocrText,
  title,
  className = "",
}: SideBySideViewerProps) {
  const t = useTranslations("vault");
  const containerRef = useRef<HTMLDivElement>(null);
  const [splitPosition, setSplitPosition] = useState(50); // percentage
  const isDragging = useRef(false);

  const isPdf =
    documentUrl.toLowerCase().endsWith(".pdf") ||
    documentUrl.includes("application/pdf");
  const isImage = /\.(jpe?g|png|gif|webp|bmp|svg)$/i.test(documentUrl);

  const handleMouseDown = useCallback(() => {
    isDragging.current = true;
    document.body.style.cursor = "col-resize";
    document.body.style.userSelect = "none";
  }, []);

  const handleMouseMove = useCallback((e: React.MouseEvent) => {
    if (!isDragging.current || !containerRef.current) return;
    const rect = containerRef.current.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const pct = Math.min(Math.max((x / rect.width) * 100, 15), 85);
    setSplitPosition(pct);
  }, []);

  const handleMouseUp = useCallback(() => {
    isDragging.current = false;
    document.body.style.cursor = "";
    document.body.style.userSelect = "";
  }, []);

  return (
    <div className={cn("rounded-lg border bg-white shadow-sm", className)}>
      {/* Header */}
      <div className="border-b px-4 py-3">
        <h2 className="text-lg font-semibold text-gray-900">{title}</h2>
      </div>

      {/* Split container */}
      <div
        ref={containerRef}
        className="relative flex min-h-[500px]"
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        onMouseLeave={handleMouseUp}
        role="region"
        aria-label={t("sideBySideLabel")}
      >
        {/* Left panel: document */}
        <div
          className="overflow-auto border-r"
          style={{ width: `${splitPosition}%` }}
        >
          <div className="sticky top-0 border-b bg-gray-50 px-3 py-2">
            <span className="text-xs font-medium uppercase tracking-wider text-gray-500">
              {t("sideBySideDocument")}
            </span>
          </div>
          <div className="h-full min-h-[460px]">
            {isPdf ? (
              <iframe
                src={documentUrl}
                title={`${title} - Document`}
                className="h-full w-full border-0"
                style={{ minHeight: "460px" }}
              />
            ) : isImage ? (
              <div className="flex items-center justify-center p-4">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={documentUrl}
                  alt={title}
                  className="max-h-[600px] max-w-full object-contain"
                />
              </div>
            ) : (
              <div className="flex items-center justify-center p-8 text-sm text-gray-500">
                {t("sideBySideUnsupported")}
              </div>
            )}
          </div>
        </div>

        {/* Drag handle */}
        <div
          className="relative z-10 flex w-2 flex-shrink-0 cursor-col-resize items-center justify-center bg-gray-100 hover:bg-gray-200 active:bg-brand-100 transition-colors"
          onMouseDown={handleMouseDown}
          role="separator"
          aria-orientation="vertical"
          aria-valuenow={Math.round(splitPosition)}
          aria-valuemin={15}
          aria-valuemax={85}
          aria-label="Resize panels"
          tabIndex={0}
          onKeyDown={(e) => {
            if (e.key === "ArrowLeft") {
              setSplitPosition((p) => Math.max(p - 2, 15));
            } else if (e.key === "ArrowRight") {
              setSplitPosition((p) => Math.min(p + 2, 85));
            }
          }}
        >
          <div className="flex flex-col gap-0.5">
            <span className="block h-1 w-1 rounded-full bg-gray-400" />
            <span className="block h-1 w-1 rounded-full bg-gray-400" />
            <span className="block h-1 w-1 rounded-full bg-gray-400" />
          </div>
        </div>

        {/* Right panel: OCR text */}
        <div className="flex-1 overflow-auto">
          <div className="sticky top-0 border-b bg-gray-50 px-3 py-2">
            <span className="text-xs font-medium uppercase tracking-wider text-gray-500">
              {t("sideBySideOCR")}
            </span>
          </div>
          <div className="p-4">
            {ocrText ? (
              <pre className="whitespace-pre-wrap font-mono text-sm leading-relaxed text-gray-800">
                {ocrText}
              </pre>
            ) : (
              <p className="text-sm text-gray-500 italic">
                {t("sideBySideNoOCR")}
              </p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

"use client";

import { useCallback, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { Upload, CheckCircle, FileUp, X } from "lucide-react";
import { cn } from "@/lib/utils";
import * as Progress from "@radix-ui/react-progress";

interface DocumentUploaderProps {
  orgId: string;
  onUploadComplete: () => void;
  onClose: () => void;
}

const DOCUMENT_TYPES = [
  "statutory",
  "resolution",
  "share_cert",
  "license",
  "tax",
  "other",
] as const;

type UploadState = "idle" | "selected" | "uploading" | "success" | "error";

export function DocumentUploader({
  orgId,
  onUploadComplete,
  onClose,
}: DocumentUploaderProps) {
  const t = useTranslations("vault");
  const tc = useTranslations("common");
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const [docType, setDocType] = useState<string>("");
  const [uploadState, setUploadState] = useState<UploadState>("idle");
  const [progress, setProgress] = useState(0);
  const [isDragOver, setIsDragOver] = useState(false);

  const handleFileSelect = useCallback((selectedFile: File) => {
    const maxSize = 25 * 1024 * 1024; // 25MB
    if (selectedFile.size > maxSize) {
      return;
    }
    setFile(selectedFile);
    setUploadState("selected");
  }, []);

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setIsDragOver(false);
      const droppedFile = e.dataTransfer.files[0];
      if (droppedFile) {
        handleFileSelect(droppedFile);
      }
    },
    [handleFileSelect]
  );

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(false);
  }, []);

  const handleUpload = useCallback(async () => {
    if (!file || !docType) return;

    setUploadState("uploading");
    setProgress(0);

    try {
      const formData = new FormData();
      formData.append("file", file);
      formData.append("document_type", docType);

      const token = localStorage.getItem("access_token");
      const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

      const xhr = new XMLHttpRequest();
      xhr.open("POST", `${apiUrl}/api/v1/org/${orgId}/vault/documents`);
      if (token) {
        xhr.setRequestHeader("Authorization", `Bearer ${token}`);
      }

      xhr.upload.onprogress = (event) => {
        if (event.lengthComputable) {
          setProgress(Math.round((event.loaded / event.total) * 100));
        }
      };

      xhr.onload = () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          setUploadState("success");
          onUploadComplete();
        } else {
          setUploadState("error");
        }
      };

      xhr.onerror = () => {
        setUploadState("error");
      };

      xhr.send(formData);
    } catch {
      setUploadState("error");
    }
  }, [file, docType, orgId, onUploadComplete]);

  const handleReset = useCallback(() => {
    setFile(null);
    setDocType("");
    setUploadState("idle");
    setProgress(0);
  }, []);

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-gray-900">{t("uploadTitle")}</h2>
        <button
          type="button"
          onClick={onClose}
          className="rounded-lg p-1 text-gray-400 hover:text-gray-600 hover:bg-gray-100"
          aria-label={tc("close")}
        >
          <X className="h-5 w-5" />
        </button>
      </div>

      {uploadState === "success" ? (
        <div className="flex flex-col items-center gap-3 py-8">
          <CheckCircle className="h-12 w-12 text-green-500" />
          <p className="text-lg font-medium text-gray-900">{t("uploadSuccess")}</p>
          <button
            type="button"
            onClick={handleReset}
            className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
          >
            {t("uploadAnother")}
          </button>
        </div>
      ) : (
        <>
          {/* Drag and drop zone */}
          <div
            role="button"
            tabIndex={0}
            onDrop={handleDrop}
            onDragOver={handleDragOver}
            onDragLeave={handleDragLeave}
            onClick={() => fileInputRef.current?.click()}
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === " ") {
                fileInputRef.current?.click();
              }
            }}
            className={cn(
              "flex flex-col items-center gap-3 rounded-lg border-2 border-dashed p-8 text-center transition-colors cursor-pointer",
              isDragOver
                ? "border-brand-500 bg-brand-50"
                : file
                  ? "border-green-300 bg-green-50"
                  : "border-gray-300 hover:border-gray-400 hover:bg-gray-50"
            )}
          >
            <input
              ref={fileInputRef}
              type="file"
              className="hidden"
              accept=".pdf,.docx,.xlsx,.jpg,.jpeg,.png"
              onChange={(e) => {
                const selectedFile = e.target.files?.[0];
                if (selectedFile) handleFileSelect(selectedFile);
              }}
            />
            {file ? (
              <>
                <FileUp className="h-10 w-10 text-green-500" />
                <div>
                  <p className="font-medium text-gray-900">{file.name}</p>
                  <p className="text-sm text-gray-500">
                    {(file.size / (1024 * 1024)).toFixed(2)} MB
                  </p>
                </div>
              </>
            ) : (
              <>
                <Upload className="h-10 w-10 text-gray-400" />
                <div>
                  <p className="font-medium text-gray-700">{t("dragAndDrop")}</p>
                  <p className="mt-1 text-sm text-gray-500">{t("supportedFormats")}</p>
                  <p className="text-xs text-gray-400">{t("maxFileSize")}</p>
                </div>
              </>
            )}
          </div>

          {/* Document type selector */}
          <div>
            <label
              htmlFor="doc-type"
              className="mb-1.5 block text-sm font-medium text-gray-700"
            >
              {t("selectType")}
            </label>
            <select
              id="doc-type"
              value={docType}
              onChange={(e) => setDocType(e.target.value)}
              className="w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500"
            >
              <option value="">{t("selectType")}</option>
              {DOCUMENT_TYPES.map((type) => (
                <option key={type} value={type}>
                  {type.replace(/_/g, " ").replace(/\b\w/g, (l) => l.toUpperCase())}
                </option>
              ))}
            </select>
          </div>

          {/* Progress bar */}
          {uploadState === "uploading" && (
            <div className="space-y-2">
              <div className="flex items-center justify-between text-sm">
                <span className="text-gray-600">{t("uploading")}</span>
                <span className="font-medium text-gray-900">{progress}%</span>
              </div>
              <Progress.Root className="relative h-2 w-full overflow-hidden rounded-full bg-gray-200">
                <Progress.Indicator
                  className="h-full bg-brand-500 transition-transform duration-300"
                  style={{ transform: `translateX(-${100 - progress}%)` }}
                />
              </Progress.Root>
            </div>
          )}

          {/* Error state */}
          {uploadState === "error" && (
            <p className="text-sm text-red-600">{tc("error")}</p>
          )}

          {/* Actions */}
          <div className="flex justify-end gap-3">
            <button
              type="button"
              onClick={onClose}
              className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
            >
              {tc("cancel")}
            </button>
            <button
              type="button"
              onClick={handleUpload}
              disabled={!file || !docType || uploadState === "uploading"}
              className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-medium text-white hover:bg-brand-700 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {uploadState === "uploading" ? t("uploading") : tc("upload")}
            </button>
          </div>
        </>
      )}
    </div>
  );
}

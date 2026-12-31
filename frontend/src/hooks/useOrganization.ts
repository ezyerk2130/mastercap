"use client";

import { createContext, useContext, useMemo } from "react";
import { useAuth } from "@/lib/auth";

interface OrgContextValue {
  orgId: string;
  orgName: string;
}

export const OrgContext = createContext<OrgContextValue | null>(null);

export function useOrganization(): OrgContextValue {
  const context = useContext(OrgContext);
  if (!context) {
    throw new Error("useOrganization must be used within an OrgProvider");
  }
  return context;
}

/**
 * Hook that derives org info from the authenticated user.
 * Used internally by OrgProvider.
 */
function getStoredOrgName(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem("org_name") ?? "";
}

export function useOrgFromAuth(): OrgContextValue {
  const { user } = useAuth();

  return useMemo(
    () => ({
      orgId: user?.org_id ?? "",
      orgName: getStoredOrgName(),
    }),
    [user?.org_id]
  );
}

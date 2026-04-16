"use client";

import type { ReactNode } from "react";
import { OrgContext, useOrgFromAuth } from "@/hooks/useOrganization";

export function OrgProvider({ children }: { children: ReactNode }) {
  const orgValue = useOrgFromAuth();

  return <OrgContext.Provider value={orgValue}>{children}</OrgContext.Provider>;
}

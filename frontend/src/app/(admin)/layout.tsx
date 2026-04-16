"use client";

import { useTranslations } from "next-intl";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth";

const adminNavItems = [
  { href: "/pipeline", labelKey: "pipeline" },
  { href: "/verify", labelKey: "verify" },
  { href: "/config", labelKey: "config" },
];

export default function AdminLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const t = useTranslations("admin");
  const tc = useTranslations("common");
  const pathname = usePathname();
  const { user } = useAuth();

  return (
    <div className="flex min-h-screen">
      <aside className="fixed inset-y-0 left-0 z-50 w-64 border-r bg-gray-900 text-white">
        <div className="flex h-16 items-center border-b border-gray-700 px-6">
          <Link href="/pipeline" className="text-xl font-bold text-blue-400">
            MasterCap Admin
          </Link>
        </div>
        <nav className="space-y-1 px-3 py-4">
          {adminNavItems.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                pathname === item.href
                  ? "bg-gray-800 text-white"
                  : "text-gray-300 hover:bg-gray-800 hover:text-white"
              )}
            >
              {t(item.labelKey)}
            </Link>
          ))}

          <div className="my-4 border-t border-gray-700" />

          <Link
            href="/overview"
            className="flex items-center rounded-lg px-3 py-2 text-sm font-medium text-gray-400 transition-colors hover:bg-gray-800 hover:text-white"
          >
            <svg
              className="mr-2 h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              strokeWidth={2}
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M15 19l-7-7 7-7"
              />
            </svg>
            {t("backToDashboard")}
          </Link>
        </nav>
      </aside>

      <main className="ml-64 flex-1">
        <header className="sticky top-0 z-40 flex h-16 items-center border-b bg-white px-6">
          <span className="text-sm font-medium text-gray-500">
            {t("internalPanel")}
          </span>
        </header>
        <div className="p-6">{children}</div>
      </main>
    </div>
  );
}

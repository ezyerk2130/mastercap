"use client";

import { useTranslations } from "next-intl";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth";

const navItems = [
  { href: "/overview", labelKey: "overview" },
  { href: "/cap-table", labelKey: "capTable" },
  { href: "/governance", labelKey: "governance" },
  { href: "/vault", labelKey: "vault" },
  { href: "/compliance", labelKey: "compliance" },
  { href: "/esop", labelKey: "esop" },
  { href: "/settings", labelKey: "settings" },
];

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const t = useTranslations("nav");
  const pathname = usePathname();
  const { user } = useAuth();

  return (
    <div className="flex min-h-screen">
      {/* Sidebar */}
      <aside className="fixed inset-y-0 left-0 z-50 w-64 border-r bg-white">
        <div className="flex h-16 items-center border-b px-6">
          <Link href="/overview" className="text-xl font-bold text-brand-600">
            MasterCap
          </Link>
        </div>
        <nav className="space-y-1 px-3 py-4">
          {navItems.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                pathname === item.href
                  ? "bg-brand-50 text-brand-700"
                  : "text-gray-700 hover:bg-gray-100"
              )}
            >
              {t(item.labelKey)}
            </Link>
          ))}

          {user?.is_internal && (
            <>
              <div className="my-4 border-t border-gray-200" />
              <Link
                href="/pipeline"
                className="flex items-center rounded-lg px-3 py-2 text-sm font-medium text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900"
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
                    d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
                  />
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
                  />
                </svg>
                {t("adminPanel")}
              </Link>
            </>
          )}
        </nav>
      </aside>

      {/* Main content */}
      <main className="ml-64 flex-1">
        <header className="sticky top-0 z-40 flex h-16 items-center border-b bg-white px-6">
          <div className="flex flex-1 items-center justify-end space-x-4">
            {/* TODO: User menu, notifications, locale switcher */}
          </div>
        </header>
        <div className="p-6">{children}</div>
      </main>
    </div>
  );
}

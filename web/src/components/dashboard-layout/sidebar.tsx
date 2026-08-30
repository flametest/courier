"use client";

import { Icon } from "@iconify/react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ModuleDef } from "@/config/navigation";

// White rail with a #e4dfe1 hairline, brand mark on top, neutral-gray selected
// state instead of a colored pill (admin console pattern).
export function Sidebar({ modules }: { modules: ModuleDef[] }) {
  const pathname = usePathname();

  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-default-200 bg-content1">
      <div className="flex items-center gap-2 px-5 pt-6 pb-7">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary">
          <Icon icon="solar:letter-bold" width={18} className="text-white" />
        </div>
        <div className="flex flex-col">
          <span className="text-base font-semibold leading-tight">
            Courier
          </span>
          <span className="text-[11px] leading-tight text-default-500">
            Notification Service
          </span>
        </div>
      </div>

      <nav className="flex flex-1 flex-col gap-6 overflow-y-auto px-2 pb-4">
        {modules.map((mod) => (
          <div key={mod.key} className="flex flex-col gap-0.5">
            <div className="flex items-center gap-1.5 px-3 pb-1.5 text-xs font-medium text-default-600">
              <Icon icon={mod.icon} width={14} />
              {mod.title}
            </div>
            {mod.sections.map((section) => (
              <div key={section.key} className="flex flex-col gap-0.5">
                {mod.sections.length > 1 && (
                  <div className="px-3 pt-1.5 pb-1 text-[11px] text-default-500">
                    {section.title}
                  </div>
                )}
                {section.items.map((item) => {
                  const active =
                    pathname === item.href ||
                    pathname.startsWith(item.href + "/");
                  return (
                    <Link
                      key={item.key}
                      href={item.href}
                      aria-current={active ? "page" : undefined}
                      className={`flex h-10 items-center gap-2.5 rounded-lg px-3 text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-primary ${
                        active
                          ? "bg-default font-semibold text-default-900"
                          : "font-medium text-default-600 hover:bg-default-100/60 hover:text-default-900"
                      }`}
                    >
                      <Icon icon={item.icon} width={18} />
                      {item.title}
                    </Link>
                  );
                })}
              </div>
            ))}
          </div>
        ))}
      </nav>

      <div className="border-t border-default-200 px-4 py-3 text-[11px] text-default-400">
        async delivery via taskd
      </div>
    </aside>
  );
}

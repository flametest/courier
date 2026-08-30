import type { ModuleDef } from "@/config/navigation";
import { Sidebar } from "./sidebar";

export function DashboardLayout({
  modules,
  children,
}: {
  modules: ModuleDef[];
  children: React.ReactNode;
}) {
  return (
    <>
      <Sidebar modules={modules} />
      <main className="h-full flex-1 overflow-y-auto">{children}</main>
    </>
  );
}

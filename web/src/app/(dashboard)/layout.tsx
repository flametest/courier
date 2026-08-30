import { DashboardLayout } from "@/components/dashboard-layout/dashboard";
import { modules } from "@/config/navigation";

export default function Layout({ children }: { children: React.ReactNode }) {
  return <DashboardLayout modules={modules}>{children}</DashboardLayout>;
}

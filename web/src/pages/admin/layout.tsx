import { Outlet } from '@tanstack/react-router';

import { AppFooter } from '@/components/layout/app-footer';
import { ScrollToTop } from '@/components/layout/scroll-to-top';
import { DashboardNavbar } from '@/components/navigation/dashboard-navbar';

export default function AdminLayout() {
  return (
    <div className="flex min-h-screen flex-col bg-background">
      <ScrollToTop />
      <DashboardNavbar mode="admin" />
      <main className="flex flex-1 flex-col">
        <Outlet />
      </main>
      <AppFooter />
    </div>
  );
}

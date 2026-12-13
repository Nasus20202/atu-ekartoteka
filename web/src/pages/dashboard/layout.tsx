import { Outlet } from '@tanstack/react-router';

import { AppFooter } from '@/components/layout/app-footer';
import { ScrollToTop } from '@/components/layout/scroll-to-top';
import { DashboardChrome } from '@/components/navigation/dashboard-chrome';

export default function DashboardLayout() {
  return (
    <div className="flex min-h-screen flex-col">
      <ScrollToTop />
      <DashboardChrome />
      <div className="flex flex-1 flex-col">
        <Outlet />
      </div>
      <AppFooter />
    </div>
  );
}

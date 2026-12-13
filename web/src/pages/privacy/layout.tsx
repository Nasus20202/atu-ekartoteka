import { Outlet } from '@tanstack/react-router';

import { AppFooter } from '@/components/layout/app-footer';

export default function PrivacyLayout() {
  return (
    <div className="flex min-h-screen flex-col bg-background">
      <div className="flex flex-1 flex-col">
        <Outlet />
      </div>
      <AppFooter />
    </div>
  );
}

import { Outlet } from 'react-router';

import { AuthShell } from '@/components/layout/auth-shell';

export default function AuthGroupLayout() {
  return (
    <AuthShell>
      <Outlet />
    </AuthShell>
  );
}

import { Navigate } from '@/platform/router';

/** The admin area opens its apartments; the guard of `/admin` has already checked the account. */
export default function AdminPage() {
  return <Navigate to="/admin/apartments" replace />;
}

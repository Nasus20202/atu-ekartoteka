import { REVEAL_CLASS } from '@/components/layout/reveal';
import { QueryScope } from '@/components/providers/query-scope';
import { AdminUsersContent } from '@/components/users/admin-users-content';
import { UsersPageSkeleton } from '@/components/users/users-page-skeleton';
import { buildUsersQuery } from '@/components/users/utils';
import {
  LIST_VIEW_STORAGE_KEYS,
  useListViewMode,
} from '@/hooks/use-list-view-mode';
import { AccountStatus } from '@/lib/auth/types/account';
import type { UserDto } from '@/lib/users/dto/user-dto';
import { isApiForbidden, useApiData } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';
const FIRST_PAGE = 1;

interface UsersPageResponse {
  users: UserDto[];
  pagination: { page: number; totalPages: number; total: number };
}

/** The pending users, which is the filter the page opens with. */
export function AdminUsersSection() {
  const [viewMode] = useListViewMode(LIST_VIEW_STORAGE_KEYS.users);
  const path = `/api/admin/users?${buildUsersQuery(
    AccountStatus.PENDING,
    FIRST_PAGE,
    ''
  )}`;
  const { data, error, isLoading } = useApiData<UsersPageResponse>(path);

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (isLoading || !data) {
    return <UsersPageSkeleton mode={viewMode} />;
  }

  return (
    <div className={REVEAL_CLASS}>
      <QueryScope>
        <AdminUsersContent
          initialPage={{
            items: data.users,
            page: data.pagination.page,
            totalPages: data.pagination.totalPages,
            total: data.pagination.total,
          }}
          initialViewMode={viewMode}
        />
      </QueryScope>
    </div>
  );
}

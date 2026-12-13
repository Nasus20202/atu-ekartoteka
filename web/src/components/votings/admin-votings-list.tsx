import { REVEAL_CLASS } from '@/components/layout/reveal';
import { AdminVotingsBrowser } from '@/components/votings/admin-votings-browser';
import { AdminVotingsSkeleton } from '@/components/votings/admin-votings-skeleton';
import type { HoaOption } from '@/components/votings/use-hoa-options';
import {
  LIST_VIEW_STORAGE_KEYS,
  useListViewMode,
} from '@/hooks/use-list-view-mode';
import type { AdminVotingListDto } from '@/lib/voting/dto/voting-detail-dto';
import {
  toVotingListQuery,
  VOTING_LIST_PARAMS,
} from '@/lib/voting/rules/voting-list-query';
import { isApiForbidden, useApiData } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';
import { useSearchParams } from '@/platform/router/hooks';

const DASHBOARD_PATH = '/dashboard';
const LIST_PATH = '/api/admin/votings';
const HOAS_PATH = '/api/admin/hoa';

interface HoasResponse {
  homeownersAssociations: HoaOption[];
}

/** Builds the list request from the query, names as in the address. */
function listPath(params: URLSearchParams): string {
  const query = toVotingListQuery(Object.fromEntries(params));
  const search = new URLSearchParams();
  if (query.hoaId) search.set(VOTING_LIST_PARAMS.hoa, query.hoaId);
  if (query.status) search.set(VOTING_LIST_PARAMS.status, query.status);
  search.set(VOTING_LIST_PARAMS.sort, query.sort.key);
  search.set(VOTING_LIST_PARAMS.order, query.sort.direction);
  return `${LIST_PATH}?${search}`;
}

export function AdminVotingsList() {
  const searchParams = useSearchParams();
  const [viewMode] = useListViewMode(LIST_VIEW_STORAGE_KEYS.votings);
  const query = toVotingListQuery(Object.fromEntries(searchParams));
  const {
    data: listData,
    error,
    isLoading,
  } = useApiData<AdminVotingListDto>(listPath(searchParams));
  const votings = listData?.votings;
  const { data: hoaData } = useApiData<HoasResponse>(HOAS_PATH);

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (isLoading || !votings) return <AdminVotingsSkeleton mode={viewMode} />;

  return (
    <div className={REVEAL_CLASS}>
      <AdminVotingsBrowser
        votings={votings}
        query={query}
        hoas={hoaData?.homeownersAssociations ?? []}
        initialViewMode={viewMode}
      />
    </div>
  );
}

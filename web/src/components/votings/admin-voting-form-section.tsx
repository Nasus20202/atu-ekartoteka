import { REVEAL_CLASS } from '@/components/layout/reveal';
import { FormCardSkeleton } from '@/components/skeletons/form-card-skeleton';
import type { HoaOption } from '@/components/votings/use-hoa-options';
import type { VotingFormValues } from '@/components/votings/use-voting-form';
import { VotingForm } from '@/components/votings/voting-form';
import type { AdminVotingDetailDto } from '@/lib/voting/dto/voting-detail-dto';
import { isEditableStatus } from '@/lib/voting/rules/voting-status';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';
const HOAS_PATH = '/api/admin/hoa';

interface HoasResponse {
  homeownersAssociations: HoaOption[];
}

interface Props {
  votingId?: string;
}

const EMPTY_VALUES: VotingFormValues = {
  hoaId: '',
  title: '',
  description: '',
  endsAt: null,
  allowAbstain: true,
  questions: [],
};

/** The form for a new voting, or for an existing draft. */
export function AdminVotingFormSection({ votingId }: Props) {
  const { data: hoaData } = useApiData<HoasResponse>(HOAS_PATH);
  const {
    data: detail,
    error,
    isLoading,
  } = useApiData<AdminVotingDetailDto>(
    votingId ? `/api/admin/votings/${votingId}` : null
  );

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    if (isApiNotFoundError(error)) throwNotFound();
    throw error;
  }
  if (votingId && (isLoading || !detail)) return <FormCardSkeleton />;
  if (!hoaData) return <FormCardSkeleton />;

  const voting = detail?.voting;
  if (votingId && (!voting || !isEditableStatus(voting.status))) {
    throwNotFound();
  }

  const initial: VotingFormValues = voting
    ? {
        votingId: voting.id,
        hoaId: voting.hoaId,
        title: voting.title,
        description: voting.description ?? '',
        endsAt: voting.endsAt,
        allowAbstain: voting.allowAbstain,
        locked: (detail?.ballots.length ?? 0) > 0,
        questions: voting.questions.map((question) => question.text),
      }
    : EMPTY_VALUES;

  return (
    <div className={REVEAL_CLASS}>
      <VotingForm initial={initial} hoas={hoaData.homeownersAssociations} />
    </div>
  );
}

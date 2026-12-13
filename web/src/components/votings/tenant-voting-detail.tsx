import { REVEAL_CLASS } from '@/components/layout/reveal';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { OwnAnswersCard } from '@/components/votings/own-answers-card';
import { VotingBallot } from '@/components/votings/voting-ballot';
import { VotingSummaryCard } from '@/components/votings/voting-summary-card';
import type { TenantVotingDetailDto } from '@/lib/voting/dto/voting-detail-dto';
import { VotingStatus } from '@/lib/voting/types/voting';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

interface Props {
  votingId: string;
}

export function TenantVotingDetail({ votingId }: Props) {
  const { data, error, isLoading } = useApiData<TenantVotingDetailDto>(
    `/api/votings/${votingId}`
  );

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    if (isApiNotFoundError(error)) throwNotFound();
    throw error;
  }
  if (isLoading || !data) return null;

  const { voting, ownBallots, waitingApartments, ownedApartmentCount, open } =
    data;
  const closed = voting.status === VotingStatus.CLOSED;

  return (
    <div className={`space-y-6 ${REVEAL_CLASS}`}>
      <VotingSummaryCard
        voting={voting}
        deadlinePassed={voting.status === VotingStatus.ACTIVE && !open}
      />
      {closed && (
        <Alert>
          <AlertDescription>
            Głosowanie zostało zakończone. Nie można już oddać głosu.
          </AlertDescription>
        </Alert>
      )}
      {ownBallots.map((ballot) => (
        <OwnAnswersCard
          key={ballot.id}
          questions={voting.questions}
          ballot={ballot}
        />
      ))}
      {open && waitingApartments.length > 0 && (
        <VotingBallot
          votingId={voting.id}
          questions={voting.questions}
          allowAbstain={voting.allowAbstain}
          apartments={waitingApartments}
          severalOwned={ownedApartmentCount > 1}
        />
      )}
      {!closed && !open && (
        <Alert>
          <AlertDescription>
            Termin głosowania minął, więc nie można już oddać głosu.
          </AlertDescription>
        </Alert>
      )}
    </div>
  );
}

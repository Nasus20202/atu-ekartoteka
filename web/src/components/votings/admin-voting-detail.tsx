import { REVEAL_CLASS } from '@/components/layout/reveal';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { MeetingBallotsCard } from '@/components/votings/meeting-ballots-card';
import { NotifyVotersDialog } from '@/components/votings/notify-voters-dialog';
import { VotingResults } from '@/components/votings/voting-results';
import { VotingStatusActions } from '@/components/votings/voting-status-actions';
import { VotingSummaryCard } from '@/components/votings/voting-summary-card';
import { VotingVotersTable } from '@/components/votings/voting-voters-table';
import type { AdminVotingDetailDto } from '@/lib/voting/dto/voting-detail-dto';
import { formatPercent } from '@/lib/voting/rules/results';
import { voteChoices } from '@/lib/voting/rules/voting-status';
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

export function AdminVotingDetail({ votingId }: Props) {
  const { data, error, isLoading } = useApiData<AdminVotingDetailDto>(
    `/api/admin/votings/${votingId}`
  );

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    if (isApiNotFoundError(error)) throwNotFound();
    throw error;
  }
  if (isLoading || !data) return null;

  const {
    voting,
    ballots,
    eligibleVoters,
    results,
    totalShare,
    withoutShareCount,
    sharesAddUp,
    ballotCount,
    apartmentTotal,
    turnoutByApartmentsPercent,
    turnoutBySharePercent,
  } = data;
  const isDraft = voting.status === VotingStatus.DRAFT;
  const canNotify =
    voting.status === VotingStatus.ACTIVE &&
    (voting.endsAt === null ||
      new Date(voting.endsAt).getTime() > new Date().getTime());

  return (
    <div className={`space-y-6 ${REVEAL_CLASS}`}>
      <VotingSummaryCard
        voting={voting}
        deadlinePassed={voting.status === VotingStatus.ACTIVE && !canNotify}
        stats={[
          { label: 'Oddane głosy', value: String(ballotCount) },
          { label: 'Uprawnione lokale', value: String(apartmentTotal) },
          {
            label: 'Frekwencja (lokale)',
            value: `${turnoutByApartmentsPercent}%`,
          },
          {
            label: 'Frekwencja (udziały)',
            value: formatPercent(turnoutBySharePercent),
          },
        ]}
        actions={
          <div className="flex flex-wrap gap-2">
            <VotingStatusActions votingId={voting.id} status={voting.status} />
            {canNotify && (
              <NotifyVotersDialog
                votingId={voting.id}
                voters={eligibleVoters}
              />
            )}
          </div>
        }
      />

      {isDraft ? (
        <>
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Pytania</CardTitle>
            </CardHeader>
            <CardContent>
              <ol className="list-decimal space-y-2 pl-5">
                {voting.questions.map((question) => (
                  <li key={question.id}>{question.text}</li>
                ))}
              </ol>
            </CardContent>
          </Card>
          <MeetingBallotsCard
            votingId={voting.id}
            questions={voting.questions}
            choices={voteChoices(voting.allowAbstain)}
            ballots={ballots}
          />
        </>
      ) : (
        <Tabs defaultValue="results">
          <TabsList>
            <TabsTrigger value="results">Wyniki</TabsTrigger>
            <TabsTrigger value="voters">Oddane głosy</TabsTrigger>
          </TabsList>
          <TabsContent value="results">
            <VotingResults
              results={results}
              choices={voteChoices(voting.allowAbstain)}
              decided={voting.status !== VotingStatus.ACTIVE}
              withoutShare={withoutShareCount}
              sharesAddUp={sharesAddUp}
              totalShare={totalShare}
            />
          </TabsContent>
          <TabsContent value="voters">
            <VotingVotersTable voters={ballots} questions={voting.questions} />
          </TabsContent>
        </Tabs>
      )}
    </div>
  );
}

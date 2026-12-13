import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { VoteConfirmationView } from '@/components/votings/vote-confirmation-view';
import type { ApartmentBallotDto } from '@/lib/voting/dto/own-ballot-dto';
import type { VotingDto } from '@/lib/voting/dto/voting-dto';
import { useApiData } from '@/pages/dashboard/use-api-data';

/** `GET /api/votings/confirm/{token}` */
interface VoteLink {
  voting: VotingDto;
  ballots: ApartmentBallotDto[];
}

interface Props {
  token: string;
}

const TOKEN_PATTERN = /^[A-Za-z0-9_-]{43}$/;

/**
 * Checks the emailed link for the signed-in owner and shows it. Any refusal
 * (unknown, expired, used or foreign link) shows the same unusable view.
 */
export function VoteConfirmationLoader({ token }: Props) {
  const wellFormed = TOKEN_PATTERN.test(token);
  const { data, error, isLoading } = useApiData<VoteLink>(
    wellFormed ? `/api/votings/confirm/${token}` : null
  );

  if (!wellFormed) return <VoteConfirmationView link={null} />;
  if (isLoading && !error) return <CardListSkeleton cards={1} rows={3} />;
  // A refetch that fails after the link was read (the cast consumed it, then
  // the mutation invalidated every query) must not replace the loaded card.
  if (!data) return <VoteConfirmationView link={null} />;

  return (
    <VoteConfirmationView
      link={{
        token,
        votingTitle: data.voting.title,
        questions: data.voting.questions,
        ballots: data.ballots,
      }}
    />
  );
}

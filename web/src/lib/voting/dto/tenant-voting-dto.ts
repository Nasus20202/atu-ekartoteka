import type { VotingStatus } from '@/lib/voting/types/voting';

/** `GET /api/votings` and `GET /api/dashboard/votings` rows. */
export interface TenantVotingDto {
  id: string;
  title: string;
  status: VotingStatus;
  endsAt: string | null;
  hoaName: string;
  questionCount: number;
  apartmentCount: number;
  votedApartmentCount: number;
  /** Active and before its deadline: ballots are still accepted. */
  open: boolean;
  /** An open voting in which at least one of the user's apartments has not voted. */
  awaitingVote: boolean;
}

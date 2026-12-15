import type { BallotApartment } from '@/components/votings/ballot-apartment';
import type { EligibleVoterDto } from '@/lib/voting/dto/eligible-voter-dto';
import type { OwnBallotDto } from '@/lib/voting/dto/own-ballot-dto';
import type { QuestionResultDto } from '@/lib/voting/dto/question-result-dto';
import type { VoterDto, VotingDto } from '@/lib/voting/dto/voting-dto';

/** `GET /api/votings/{id}` */
export interface TenantVotingDetailDto {
  voting: VotingDto;
  /** Active and before its deadline: ballots are still accepted. */
  open: boolean;
  /** Every apartment the tenant owns in the voting's association */
  ownedApartmentCount: number;
  /** The tenant's apartments that have not voted yet */
  waitingApartments: BallotApartment[];
  /** Ballots already cast for the signed-in tenant's apartments */
  ownBallots: OwnBallotDto[];
}

/** `GET /api/admin/votings/{id}` */
export interface AdminVotingDetailDto {
  voting: VotingDto;
  ballotCount: number;
  apartmentTotal: number;
  turnoutByApartmentsPercent: number;
  turnoutBySharePercent: number;
  /** Udział of the apartments that voted, as a ratio of the whole */
  participatingShare: number;
  /** Udział of all active apartments of the association, as a ratio of the whole */
  totalShare: number;
  /** Active apartments without a recorded udział; they weigh nothing */
  withoutShareCount: number;
  /** The udziały of the association add up to the whole, up to rounding */
  sharesAddUp: boolean;
  results: QuestionResultDto[];
  ballots: VoterDto[];
  eligibleVoters: EligibleVoterDto[];
  meetingApartments: { id: string; label: string }[];
}

/** `GET /api/admin/votings`: the list with the number in each status. */
export interface AdminVotingListDto {
  votings: import('@/lib/voting/dto/voting-dto').VotingListItemDto[];
  countsByStatus: Record<string, number>;
}

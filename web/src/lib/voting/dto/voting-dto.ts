import type { VoteChoice, VotingStatus } from '@/lib/voting/types/voting';

export interface VotingQuestionDto {
  id: string;
  position: number;
  text: string;
}

export interface VotingListItemDto {
  id: string;
  title: string;
  status: VotingStatus;
  endsAt: string | null;
  createdAt: string;
  hoaId: string;
  hoaName: string;
  questionCount: number;
  ballotCount: number;
}

export interface VotingDto {
  id: string;
  title: string;
  description: string | null;
  status: VotingStatus;
  endsAt: string | null;
  allowAbstain: boolean;
  hoaId: string;
  hoaName: string;
  questions: VotingQuestionDto[];
}

export interface VoterDto {
  ballotId: string;
  apartmentId?: string;
  /** The owner recorded on the apartment (from the import), whoever cast the ballot */
  owner: string;
  /** The name of the account that voted, which its user can change; null at a meeting */
  accountName: string | null;
  /** The email of the account that voted; null for a ballot cast at a meeting */
  voterEmail: string | null;
  fromMeeting: boolean;
  apartment: {
    address: string | null;
    building: string | null;
    number: string;
  };
  /** The apartment's udział as a ratio of the whole; null when not recorded */
  share: number | null;
  votedAt: string;
  answers: Record<string, VoteChoice>;
}

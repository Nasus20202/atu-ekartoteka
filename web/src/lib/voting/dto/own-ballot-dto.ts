import type { VoteAnswers } from '@/lib/voting/types/voting';

/** One apartment's answers, with the label of the apartment. */
export interface ApartmentBallotDto {
  apartmentId: string;
  apartment: string;
  answers: VoteAnswers;
}

export interface OwnBallotDto {
  id: string;
  apartment: string;
  /** The apartment's udział as a ratio of the whole; null when not recorded */
  share: number | null;
  /** Cast at a meeting and entered by an admin */
  fromMeeting: boolean;
  answers: VoteAnswers;
}

import type { VoteChoice } from '@/lib/voting/types/voting';

type ChoiceCounts = Record<VoteChoice, number>;
type ChoiceShares = Record<VoteChoice, number>;

export interface QuestionResultDto {
  questionId: string;
  text: string;
  counts: ChoiceCounts;
  total: number;
  /** Udział (ratio of the whole) of the apartments that chose each answer */
  shares: ChoiceShares;
  /** Udział of all active apartments of the HOA */
  totalShare: number;
  /** More than half of the HOA's udział voted `FOR`; votes are final, so this stays */
  passed: boolean;
  /** `FOR` could still reach a majority if the missing apartments voted for it */
  canStillPass: boolean;
}

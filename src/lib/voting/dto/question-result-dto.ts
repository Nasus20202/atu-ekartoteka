import type { VotingQuestionDto } from '@/lib/voting/dto/voting-dto';
import { canStillPass, isMajority } from '@/lib/voting/rules/results';
import type { VoteChoice } from '@/lib/voting/types/voting';

export type ChoiceCounts = Record<VoteChoice, number>;
export type ChoiceShares = Record<VoteChoice, number>;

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

export interface VoteCountRow {
  questionId: string;
  choice: VoteChoice;
  count: number;
}

export interface ShareRow {
  questionId: string;
  choice: VoteChoice;
  share: number;
}

/** Folds the grouped counts and udziały into one result per question, in question order. */
export function toQuestionResults(
  questions: VotingQuestionDto[],
  rows: VoteCountRow[],
  shareRows: ShareRow[],
  totalShare: number
): QuestionResultDto[] {
  return questions.map((question) => {
    const counts: ChoiceCounts = { FOR: 0, AGAINST: 0, ABSTAIN: 0 };
    const shares: ChoiceShares = { FOR: 0, AGAINST: 0, ABSTAIN: 0 };

    for (const row of rows) {
      if (row.questionId === question.id) counts[row.choice] += row.count;
    }
    for (const row of shareRows) {
      if (row.questionId === question.id) shares[row.choice] += row.share;
    }

    return {
      questionId: question.id,
      text: question.text,
      counts,
      total: counts.FOR + counts.AGAINST + counts.ABSTAIN,
      shares,
      totalShare,
      passed: isMajority(shares.FOR, totalShare),
      canStillPass: canStillPass(shares.AGAINST, shares.ABSTAIN, totalShare),
    };
  });
}

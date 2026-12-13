import type { VoteAnswers } from '@/lib/voting/types/voting';

/** What is picked so far, by apartment id. */
export type DraftAnswers = Record<string, Partial<VoteAnswers>>;
export type ApartmentProgress = 'empty' | 'partial' | 'complete';

/** Whether an apartment has an answer to every question, some of them, or none. */
export function progressOf(
  picked: Partial<VoteAnswers>,
  questionIds: readonly string[]
): ApartmentProgress {
  if (questionIds.every((id) => picked[id] !== undefined)) return 'complete';
  return Object.keys(picked).length > 0 ? 'partial' : 'empty';
}

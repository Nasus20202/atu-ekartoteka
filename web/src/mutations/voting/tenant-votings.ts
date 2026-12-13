import type { BallotAnswers } from '@/lib/voting/types/voting';
import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

interface RequestVoteConfirmationInput {
  votingId: string;
  answers: BallotAnswers;
}

/** Sends the confirmation link for the tenant's ballots of one voting. */
export function requestVoteConfirmation(
  input: RequestVoteConfirmationInput
): Promise<MutationResult<{ expiresAt: string }>> {
  return sendMutation('POST', `/api/votings/${input.votingId}/confirmation`, {
    answers: input.answers,
  });
}

interface ConfirmVoteActionInput {
  token: string;
  declared: boolean;
}

/** Casts the ballots stored with the emailed link. */
export function confirmVote(
  input: ConfirmVoteActionInput
): Promise<MutationResult<{ ballots: number; votingId: string }>> {
  return sendMutation('POST', `/api/votings/confirm/${input.token}`, {
    declared: input.declared,
  });
}

import type { VoteAnswers } from '@/lib/voting/types/voting';
import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

export function addMeetingBallot(input: {
  votingId: string;
  apartmentId: string | undefined;
  answers: Partial<VoteAnswers>;
}): Promise<MutationResult<{ id: string }>> {
  return sendMutation(
    'POST',
    `/api/admin/votings/${input.votingId}/meeting-ballots`,
    { apartmentId: input.apartmentId, answers: input.answers }
  );
}

export function removeMeetingBallot(input: {
  votingId: string;
  apartmentId: string;
}): Promise<MutationResult<{ id: string }>> {
  return sendMutation(
    'DELETE',
    `/api/admin/votings/${input.votingId}/meeting-ballots/${input.apartmentId}`
  );
}

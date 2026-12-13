import type { VotingStatus } from '@/lib/voting/types/voting';
import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

interface VotingPayload {
  hoaId: string;
  title: string;
  description: string;
  endsAt: string | null;
  allowAbstain: boolean;
  questions: { text: string }[];
}

interface NotifyVotersResult {
  sent: number;
  failed: number;
}

export function createVoting(
  input: VotingPayload
): Promise<MutationResult<{ id: string }>> {
  return sendMutation('POST', '/api/admin/votings', input);
}

export function updateVoting(
  input: VotingPayload & { votingId: string }
): Promise<MutationResult<{ id: string }>> {
  const { votingId, ...payload } = input;
  return sendMutation('PUT', `/api/admin/votings/${votingId}`, payload);
}

export function changeVotingStatus(input: {
  votingId: string;
  status: VotingStatus;
}): Promise<MutationResult<{ status: VotingStatus }>> {
  return sendMutation('POST', `/api/admin/votings/${input.votingId}/status`, {
    status: input.status,
  });
}

export function deleteVoting(input: {
  votingId: string;
}): Promise<MutationResult<{ id: string }>> {
  return sendMutation('DELETE', `/api/admin/votings/${input.votingId}`);
}

export function notifyVoters(input: {
  votingId: string;
  userIds: string[];
}): Promise<MutationResult<NotifyVotersResult>> {
  return sendMutation('POST', `/api/admin/votings/${input.votingId}/notify`, {
    userIds: input.userIds,
  });
}

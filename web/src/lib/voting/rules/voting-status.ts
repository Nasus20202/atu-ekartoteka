import { VoteChoice, VotingStatus } from '@/lib/voting/types/voting';

export const VOTING_STATUS_LABELS: Record<VotingStatus, string> = {
  [VotingStatus.DRAFT]: 'Wersja robocza',
  [VotingStatus.ACTIVE]: 'Aktywne',
  [VotingStatus.CLOSED]: 'Zakończone',
  [VotingStatus.ARCHIVED]: 'Zarchiwizowane',
};

export const VOTE_CHOICE_LABELS: Record<VoteChoice, string> = {
  [VoteChoice.FOR]: 'Za',
  [VoteChoice.AGAINST]: 'Przeciw',
  [VoteChoice.ABSTAIN]: 'Wstrzymał(a) się',
};

const VOTE_CHOICES = [
  VoteChoice.FOR,
  VoteChoice.AGAINST,
  VoteChoice.ABSTAIN,
] as const;

/** The answers a voting accepts. */
export function voteChoices(allowAbstain: boolean): VoteChoice[] {
  return VOTE_CHOICES.filter(
    (choice) => allowAbstain || choice !== VoteChoice.ABSTAIN
  );
}

export function isVotingStatus(value: unknown): value is VotingStatus {
  return Object.values(VotingStatus).includes(value as VotingStatus);
}

/** Only a draft can change, because ballots exist only after publication. */
export function isEditableStatus(status: VotingStatus): boolean {
  return status === VotingStatus.DRAFT;
}

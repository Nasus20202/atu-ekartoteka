import type { components } from '@/platform/api/schema';

// The statuses come from the OpenAPI schema; `satisfies` makes a missing or
// extra constant a type error.
export type VotingStatus = components['schemas']['Voting']['status'];

export const VotingStatus = {
  DRAFT: 'DRAFT',
  ACTIVE: 'ACTIVE',
  CLOSED: 'CLOSED',
  ARCHIVED: 'ARCHIVED',
} as const satisfies Record<VotingStatus, VotingStatus>;

export const VoteChoice = {
  FOR: 'FOR',
  AGAINST: 'AGAINST',
  ABSTAIN: 'ABSTAIN',
} as const;

export type VoteChoice = (typeof VoteChoice)[keyof typeof VoteChoice];

/** One answer per question id. */
export type VoteAnswers = Record<string, VoteChoice>;

/** The answers of each apartment, by apartment id; apartments vote separately. */
export type BallotAnswers = Record<string, VoteAnswers>;

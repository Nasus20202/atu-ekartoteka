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

// The answers come from the schema too: the enum of the map values is the
// `Answers` component. `satisfies` makes a missing or extra constant an error.
export type VoteAnswers = components['schemas']['Answers'];
export type VoteChoice = NonNullable<VoteAnswers[string]>;

export const VoteChoice = {
  FOR: 'FOR',
  AGAINST: 'AGAINST',
  ABSTAIN: 'ABSTAIN',
} as const satisfies Record<VoteChoice, VoteChoice>;

/** The answers of each apartment, by apartment id; apartments vote separately. */
export type BallotAnswers = components['schemas']['BallotAnswers'];

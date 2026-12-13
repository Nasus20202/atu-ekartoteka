export interface EligibleVoterDto {
  id: string;
  name: string;
  email: string;
  /** The voter's apartments in the association, each with its owner */
  apartments: { id: string; label: string }[];
  /** True once every one of the voter's apartments has a ballot. */
  hasVoted: boolean;
}

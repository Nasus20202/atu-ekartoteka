import { VoteChoice } from '@/lib/voting/types/voting';

const PERCENT = 100;
const SHARE_PERCENT_DIGITS = 2;
const APARTMENT_SHARE_DIGITS = 4;
const HALF = 0.5;
/** Absorbs floating point error when the shares add up to exactly half. */
const SHARE_EPSILON = 1e-9;
/** The imported udziały are rounded, so a sum a hair off 1 still counts as 1. */
const SHARE_SUM_TOLERANCE = 1e-4;

/** Whole-number share of `count` in `total`; zero when nobody voted. */
export function choicePercent(count: number, total: number): number {
  return total === 0 ? 0 : Math.round((count / total) * PERCENT);
}

/** Percent of `total` taken by `share`, to two decimals; zero without a total. */
export function sharePercent(share: number, total: number): number {
  if (total <= 0) return 0;
  const factor = 10 ** SHARE_PERCENT_DIGITS;

  return Math.round((share / total) * PERCENT * factor) / factor;
}

/**
 * Art. 23 ust. 2 of the Polish act on apartment ownership: a resolution needs
 * a majority of the shares, so strictly more than half. Exactly half fails.
 */
export function isMajority(forShare: number, totalShare: number): boolean {
  return totalShare > 0 && forShare - totalShare * HALF > SHARE_EPSILON;
}

/**
 * Whether `FOR` can still win: every apartment that has not voted could yet
 * vote `FOR`, while votes are final, so those that voted otherwise are lost.
 */
export function canStillPass(
  againstShare: number,
  abstainShare: number,
  totalShare: number
): boolean {
  return isMajority(totalShare - againstShare - abstainShare, totalShare);
}

/** Whether the udziały of the association add up to the whole, up to rounding. */
export function sharesAddUp(totalShare: number): boolean {
  return Math.abs(totalShare - 1) <= SHARE_SUM_TOLERANCE;
}

const percentFormat = (digits: number) =>
  new Intl.NumberFormat('pl-PL', { maximumFractionDigits: digits });

/** "12,34%" for a percent such as the one `sharePercent` returns. */
export function formatPercent(percent: number): string {
  return `${percentFormat(SHARE_PERCENT_DIGITS).format(percent)}%`;
}

/** The udział of one apartment (a ratio of the whole) as a percent; "—" without one. */
export function formatApartmentShare(ratio: number | null): string {
  return ratio === null
    ? '—'
    : `${percentFormat(APARTMENT_SHARE_DIGITS).format(ratio * PERCENT)}%`;
}

export const QuestionVerdict = {
  PASSED: 'PASSED',
  REJECTED: 'REJECTED',
  OPEN: 'OPEN',
} as const;
export type QuestionVerdict =
  (typeof QuestionVerdict)[keyof typeof QuestionVerdict];

/**
 * Whether a question is carried. Once the voting is over it is carried or not.
 * While it runs, votes are final, so a question that has a majority is carried
 * and one that cannot reach it any more is not; the rest is still open.
 */
export function questionVerdict(
  result: { passed: boolean; canStillPass: boolean },
  decided: boolean
): QuestionVerdict {
  if (result.passed) return QuestionVerdict.PASSED;
  if (decided || !result.canStillPass) return QuestionVerdict.REJECTED;

  return QuestionVerdict.OPEN;
}

export const SHARE_CHOICES = [
  VoteChoice.FOR,
  VoteChoice.AGAINST,
  VoteChoice.ABSTAIN,
] as const;

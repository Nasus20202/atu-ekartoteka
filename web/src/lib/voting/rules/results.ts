const PERCENT = 100;
const SHARE_PERCENT_DIGITS = 2;
const APARTMENT_SHARE_DIGITS = 4;
/** The imported udziały are rounded, so a sum a hair off 1 still counts as 1. */
const SHARE_SUM_TOLERANCE = 1e-4;

/** Percent of `total` taken by `share`, to two decimals; zero without a total. */
export function sharePercent(share: number, total: number): number {
  if (total <= 0) return 0;
  const factor = 10 ** SHARE_PERCENT_DIGITS;

  return Math.round((share / total) * PERCENT * factor) / factor;
}

/**
: boolean {
  return totalShare > 0 && forShare - totalShare * HALF > SHARE_EPSILON;
}

/**
: boolean {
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

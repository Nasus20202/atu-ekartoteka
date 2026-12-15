import type { QuestionResultDto } from '@/lib/voting/dto/question-result-dto';

const PERCENT = 100;
const SHARE_PERCENT_DIGITS = 2;
const APARTMENT_SHARE_DIGITS = 4;

/** Percent of `total` taken by `share`, to two decimals; zero without a total. */
export function sharePercent(share: number, total: number): number {
  if (total <= 0) return 0;
  const factor = 10 ** SHARE_PERCENT_DIGITS;

  return Math.round((share / total) * PERCENT * factor) / factor;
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

/** The server decides the verdict; the SPA only names its values. */
export type QuestionVerdict = QuestionResultDto['verdict'];
export const QuestionVerdict = {
  PASSED: 'PASSED',
  REJECTED: 'REJECTED',
  OPEN: 'OPEN',
} as const satisfies Record<QuestionVerdict, QuestionVerdict>;

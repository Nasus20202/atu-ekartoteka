import type { SortState } from '@/lib/shared/utils/sort';
import type { VotingListItemDto } from '@/lib/voting/dto/voting-dto';
import type { VotingSortKey } from '@/lib/voting/rules/voting-list-query';
import { VotingStatus } from '@/lib/voting/types/voting';

// Numeric-aware Polish order: "List 2" before "List 10"
const collator = new Intl.Collator('pl', { numeric: true });

const compareText = (a: string, b: string): number => collator.compare(a, b);

/** ISO timestamps order chronologically. */
const compareDate = (a: string, b: string): number =>
  Date.parse(a) - Date.parse(b);

// The lifecycle order of the status enum, as the database stores it
const STATUS_ORDER: Record<VotingStatus, number> = {
  [VotingStatus.DRAFT]: 0,
  [VotingStatus.ACTIVE]: 1,
  [VotingStatus.CLOSED]: 2,
  [VotingStatus.ARCHIVED]: 3,
};

type Comparator = (
  a: VotingListItemDto,
  b: VotingListItemDto,
  sign: number
) => number;

const COMPARATORS: Record<VotingSortKey, Comparator> = {
  title: (a, b, sign) => sign * compareText(a.title, b.title),
  hoa: (a, b, sign) => sign * compareText(a.hoaName, b.hoaName),
  status: (a, b, sign) =>
    sign * (STATUS_ORDER[a.status] - STATUS_ORDER[b.status]),
  questions: (a, b, sign) => sign * (a.questionCount - b.questionCount),
  ballots: (a, b, sign) => sign * (a.ballotCount - b.ballotCount),
  // A voting without a term sorts last in both directions
  endsAt: (a, b, sign) => {
    if (a.endsAt === null) return b.endsAt === null ? 0 : 1;
    if (b.endsAt === null) return -1;
    return sign * compareDate(a.endsAt, b.endsAt);
  },
  createdAt: (a, b, sign) => sign * compareDate(a.createdAt, b.createdAt),
};

/**
 * The list of votings ordered in the browser, where the whole list already
 * is; the address only narrows it. Ties fall to the newest voting, then the
 * id, as the default order does.
 */
export function sortVotingList(
  votings: VotingListItemDto[],
  sort: SortState<VotingSortKey>
): VotingListItemDto[] {
  const primary = COMPARATORS[sort.key];
  const sign = sort.direction === 'desc' ? -1 : 1;

  return [...votings].sort(
    (a, b) =>
      primary(a, b, sign) ||
      compareDate(b.createdAt, a.createdAt) ||
      compareText(a.id, b.id)
  );
}

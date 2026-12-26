import { describe, expect, it } from 'vitest';

import type { VotingListItemDto } from '@/lib/voting/dto/voting-dto';
import { sortVotingList } from '@/lib/voting/rules/sort-voting-list';

const voting = (
  overrides: Partial<VotingListItemDto> = {}
): VotingListItemDto => ({
  id: 'v1',
  title: 'Remont dachu',
  status: 'ACTIVE',
  endsAt: '2026-12-01T10:00:00.000Z',
  createdAt: '2026-06-01T10:00:00.000Z',
  hoaId: 'h1',
  hoaName: 'Wspólnota Lipowa',
  questionCount: 3,
  ballotCount: 7,
  ...overrides,
});

const ids = (votings: VotingListItemDto[]) => votings.map(({ id }) => id);

describe('sortVotingList', () => {
  it('orders titles with the numbers in them naturally', () => {
    const votings = [
      voting({ id: 'v1', title: 'List 10' }),
      voting({ id: 'v2', title: 'List 2' }),
      voting({ id: 'v3', title: 'List 1' }),
    ];

    expect(
      ids(sortVotingList(votings, { key: 'title', direction: 'asc' }))
    ).toEqual(['v3', 'v2', 'v1']);
  });

  it('orders the status by its lifecycle, not by its name', () => {
    const votings = [
      voting({ id: 'v1', status: 'ARCHIVED' }),
      voting({ id: 'v2', status: 'DRAFT' }),
      voting({ id: 'v3', status: 'CLOSED' }),
      voting({ id: 'v4', status: 'ACTIVE' }),
    ];

    expect(
      ids(sortVotingList(votings, { key: 'status', direction: 'asc' }))
    ).toEqual(['v2', 'v4', 'v3', 'v1']);
    expect(
      ids(sortVotingList(votings, { key: 'status', direction: 'desc' }))
    ).toEqual(['v1', 'v3', 'v4', 'v2']);
  });

  it('orders the counts numerically', () => {
    const votings = [
      voting({ id: 'v1', questionCount: 10 }),
      voting({ id: 'v2', questionCount: 2 }),
    ];

    expect(
      ids(sortVotingList(votings, { key: 'questions', direction: 'asc' }))
    ).toEqual(['v2', 'v1']);
  });

  it('orders the dates chronologically in both directions', () => {
    const votings = [
      voting({ id: 'v1', createdAt: '2026-06-01T10:00:00.000Z' }),
      voting({ id: 'v2', createdAt: '2025-06-01T10:00:00.000Z' }),
    ];

    expect(
      ids(sortVotingList(votings, { key: 'createdAt', direction: 'asc' }))
    ).toEqual(['v2', 'v1']);
    expect(
      ids(sortVotingList(votings, { key: 'createdAt', direction: 'desc' }))
    ).toEqual(['v1', 'v2']);
  });

  it('sorts a voting without a term last in both directions', () => {
    const votings = [
      voting({ id: 'v1', endsAt: null }),
      voting({ id: 'v2', endsAt: '2026-12-01T10:00:00.000Z' }),
      voting({ id: 'v3', endsAt: '2025-12-01T10:00:00.000Z' }),
    ];

    expect(
      ids(sortVotingList(votings, { key: 'endsAt', direction: 'asc' }))
    ).toEqual(['v3', 'v2', 'v1']);
    expect(
      ids(sortVotingList(votings, { key: 'endsAt', direction: 'desc' }))
    ).toEqual(['v2', 'v3', 'v1']);
  });

  it('breaks ties by the newest voting, then the id', () => {
    const votings = [
      voting({
        id: 'v2',
        title: 'Same',
        createdAt: '2026-06-01T10:00:00.000Z',
      }),
      voting({
        id: 'v1',
        title: 'Same',
        createdAt: '2026-06-01T10:00:00.000Z',
      }),
      voting({
        id: 'v3',
        title: 'Same',
        createdAt: '2025-06-01T10:00:00.000Z',
      }),
    ];

    expect(
      ids(sortVotingList(votings, { key: 'title', direction: 'asc' }))
    ).toEqual(['v1', 'v2', 'v3']);
  });

  it('does not mutate the given list', () => {
    const votings = [
      voting({ id: 'v1', title: 'B' }),
      voting({ id: 'v2', title: 'A' }),
    ];

    sortVotingList(votings, { key: 'title', direction: 'asc' });

    expect(ids(votings)).toEqual(['v1', 'v2']);
  });
});

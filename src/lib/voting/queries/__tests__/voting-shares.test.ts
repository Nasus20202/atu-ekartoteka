import { beforeEach, describe, expect, it, vi } from 'vitest';

import { sumHoaShares } from '@/lib/voting/queries/sum-hoa-shares';
import { sumVotingShares } from '@/lib/voting/queries/sum-voting-shares';

const db = vi.hoisted(() => ({
  apartment: { aggregate: vi.fn(), count: vi.fn() },
}));

vi.mock('@/lib/platform/database/prisma', () => ({ prisma: db }));

describe('voting share queries', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('sums the udział of the active apartments and counts those without one', async () => {
    db.apartment.aggregate.mockResolvedValue({ _sum: { shareRatio: 0.98 } });
    db.apartment.count.mockResolvedValue(2);

    expect(await sumHoaShares('h1')).toEqual({ total: 0.98, withoutShare: 2 });
    expect(db.apartment.aggregate).toHaveBeenCalledWith({
      where: { homeownersAssociationId: 'h1', isActive: true },
      _sum: { shareRatio: true },
    });
    expect(db.apartment.count).toHaveBeenCalledWith({
      where: {
        homeownersAssociationId: 'h1',
        isActive: true,
        shareRatio: null,
      },
    });
  });

  it('is zero for an association without udziały', async () => {
    db.apartment.aggregate.mockResolvedValue({ _sum: { shareRatio: null } });
    db.apartment.count.mockResolvedValue(0);

    expect(await sumHoaShares('h1')).toEqual({ total: 0, withoutShare: 0 });
  });

  it('sums every choice of every question in the database', async () => {
    db.apartment.aggregate.mockImplementation(
      async ({ where }: { where: { votingBallots: { some: object } } }) => {
        const some = where.votingBallots.some as {
          votes?: { some: { choice: string } };
        };
        const choice = some.votes?.some.choice;

        return { _sum: { shareRatio: choice === 'FOR' ? 0.4 : 0.1 } };
      }
    );

    const result = await sumVotingShares('v1', ['q1']);

    expect(result.rows).toEqual([
      { questionId: 'q1', choice: 'FOR', share: 0.4 },
      { questionId: 'q1', choice: 'AGAINST', share: 0.1 },
      { questionId: 'q1', choice: 'ABSTAIN', share: 0.1 },
    ]);
    expect(result.participating).toBe(0.1);
    expect(db.apartment.aggregate).toHaveBeenCalledWith({
      where: {
        votingBallots: {
          some: {
            votingId: 'v1',
            votes: { some: { questionId: 'q1', choice: 'FOR' } },
          },
        },
      },
      _sum: { shareRatio: true },
    });
  });
});

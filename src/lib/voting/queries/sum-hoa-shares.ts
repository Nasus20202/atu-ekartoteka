import { prisma } from '@/lib/platform/database/prisma';

/** Total udział of the HOA's active apartments, and how many have none recorded. */
export async function sumHoaShares(hoaId: string) {
  const where = { homeownersAssociationId: hoaId, isActive: true };
  const [sum, withoutShare] = await Promise.all([
    prisma.apartment.aggregate({ where, _sum: { shareRatio: true } }),
    prisma.apartment.count({ where: { ...where, shareRatio: null } }),
  ]);

  return { total: sum._sum.shareRatio ?? 0, withoutShare };
}

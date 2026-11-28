import { prisma } from '@/lib/platform/database/prisma';

/** Who voted what, for the admin. */
export function findVotingBallots(votingId: string) {
  return prisma.votingBallot.findMany({
    where: { votingId },
    orderBy: [{ createdAt: 'asc' }, { id: 'asc' }],
    select: {
      id: true,
      createdAt: true,
      user: { select: { name: true, email: true } },
      apartment: {
        select: {
          owner: true,
          address: true,
          building: true,
          number: true,
          shareRatio: true,
        },
      },
      votes: { select: { questionId: true, choice: true } },
    },
  });
}

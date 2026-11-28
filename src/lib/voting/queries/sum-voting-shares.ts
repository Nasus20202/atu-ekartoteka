import { prisma } from '@/lib/platform/database/prisma';
import type { ShareRow } from '@/lib/voting/dto/question-result-dto';
import { SHARE_CHOICES } from '@/lib/voting/rules/results';

/**
 * Udział of the apartments that voted: all of them, and per question and
 * choice. Prisma cannot group a vote by its apartment's udział, so each
 * choice of each question is summed by the database on its own.
 */
export async function sumVotingShares(votingId: string, questionIds: string[]) {
  const sum = async (ballot: object) => {
    const result = await prisma.apartment.aggregate({
      where: { votingBallots: { some: { votingId, ...ballot } } },
      _sum: { shareRatio: true },
    });

    return result._sum.shareRatio ?? 0;
  };

  const rows: ShareRow[] = await Promise.all(
    questionIds.flatMap((questionId) =>
      SHARE_CHOICES.map(async (choice) => ({
        questionId,
        choice,
        share: await sum({ votes: { some: { questionId, choice } } }),
      }))
    )
  );

  return { participating: await sum({}), rows };
}

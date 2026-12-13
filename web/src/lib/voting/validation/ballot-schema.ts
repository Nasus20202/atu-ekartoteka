import { z } from 'zod';

import { progressOf } from '@/lib/voting/rules/ballot-progress';
import { VoteChoice } from '@/lib/voting/types/voting';

const NO_COMPLETE_MESSAGE =
  'Odpowiedz na wszystkie pytania przynajmniej dla jednego lokalu';
const PARTIAL_MESSAGE = 'Dokończ odpowiedzi dla każdego lokalu albo wyczyść je';

/**
 * A ballot can be sent when at least one apartment is answered in full and
 * none is left half-way, because it would be left out without the voter noticing.
 */
export function ballotSchema(
  apartmentIds: readonly string[],
  questionIds: readonly string[]
) {
  return z
    .object({
      answers: z.record(
        z.string(),
        z.partialRecord(z.string(), z.enum(VoteChoice))
      ),
    })
    .superRefine(({ answers }, ctx) => {
      const progress = apartmentIds.map((id) =>
        progressOf(answers[id] ?? {}, questionIds)
      );

      if (!progress.includes('complete')) {
        ctx.addIssue({
          code: 'custom',
          path: ['answers'],
          message: NO_COMPLETE_MESSAGE,
        });
      }
      apartmentIds.forEach((id, index) => {
        if (progress[index] === 'partial') {
          ctx.addIssue({
            code: 'custom',
            path: ['answers', id],
            message: PARTIAL_MESSAGE,
          });
        }
      });
    });
}

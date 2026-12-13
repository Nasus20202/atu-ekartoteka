import { z } from 'zod';

import { VoteChoice } from '@/lib/voting/types/voting';

const APARTMENT_REQUIRED_MESSAGE = 'Wybierz lokal';
const ANSWER_REQUIRED_MESSAGE = 'Odpowiedz na wszystkie pytania';

/** A ballot entered at a meeting: one apartment, answered to every question. */
export function meetingBallotSchema(questionIds: readonly string[]) {
  return z
    .object({
      apartment: z
        .object({ id: z.string().min(1), label: z.string() })
        .nullable(),
      answers: z.record(z.string(), z.enum(VoteChoice)),
    })
    .superRefine((value, ctx) => {
      if (value.apartment === null) {
        ctx.addIssue({
          code: 'custom',
          path: ['apartment'],
          message: APARTMENT_REQUIRED_MESSAGE,
        });
      }
      for (const questionId of questionIds) {
        if (value.answers[questionId] === undefined) {
          ctx.addIssue({
            code: 'custom',
            path: ['answers', questionId],
            message: ANSWER_REQUIRED_MESSAGE,
          });
        }
      }
    });
}

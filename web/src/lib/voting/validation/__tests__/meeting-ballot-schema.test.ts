import { describe, expect, it } from 'vitest';

import { VoteChoice } from '@/lib/voting/types/voting';
import { meetingBallotSchema } from '@/lib/voting/validation/meeting-ballot-schema';

const QUESTIONS = ['q1', 'q2'];
const APARTMENT = { id: 'apt-1', label: 'Lipowa 1/2' };

describe('meetingBallotSchema', () => {
  const schema = meetingBallotSchema(QUESTIONS);

  it('accepts an apartment answered to every question', () => {
    expect(
      schema.safeParse({
        apartment: APARTMENT,
        answers: { q1: VoteChoice.FOR, q2: VoteChoice.AGAINST },
      }).success
    ).toBe(true);
  });

  it('requires an apartment', () => {
    const result = schema.safeParse({
      apartment: null,
      answers: { q1: VoteChoice.FOR, q2: VoteChoice.FOR },
    });

    expect(result.success).toBe(false);
    expect(result.error?.issues).toEqual([
      expect.objectContaining({ path: ['apartment'] }),
    ]);
  });

  it('requires an answer to every question', () => {
    const result = schema.safeParse({
      apartment: APARTMENT,
      answers: { q1: VoteChoice.FOR },
    });

    expect(result.success).toBe(false);
    expect(result.error?.issues).toEqual([
      expect.objectContaining({ path: ['answers', 'q2'] }),
    ]);
  });
});

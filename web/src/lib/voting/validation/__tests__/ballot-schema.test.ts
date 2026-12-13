import { describe, expect, it } from 'vitest';

import { VoteChoice } from '@/lib/voting/types/voting';
import { ballotSchema } from '@/lib/voting/validation/ballot-schema';

const APARTMENTS = ['a1', 'a2'];
const QUESTIONS = ['q1', 'q2'];
const FULL = { q1: VoteChoice.FOR, q2: VoteChoice.AGAINST };

describe('ballotSchema', () => {
  const schema = ballotSchema(APARTMENTS, QUESTIONS);

  it('accepts a ballot with one apartment answered in full', () => {
    expect(schema.safeParse({ answers: { a1: FULL } }).success).toBe(true);
  });

  it('refuses a ballot without any complete apartment', () => {
    expect(schema.safeParse({ answers: {} }).success).toBe(false);
    expect(
      schema.safeParse({ answers: { a1: { q1: VoteChoice.FOR } } }).success
    ).toBe(false);
  });

  it('refuses a ballot that leaves an apartment half-way', () => {
    const result = schema.safeParse({
      answers: { a1: FULL, a2: { q1: VoteChoice.FOR } },
    });

    expect(result.success).toBe(false);
    expect(result.error?.issues).toEqual([
      expect.objectContaining({ path: ['answers', 'a2'] }),
    ]);
  });

  it('ignores an apartment that has no answers at all', () => {
    expect(schema.safeParse({ answers: { a1: FULL, a2: {} } }).success).toBe(
      true
    );
  });
});

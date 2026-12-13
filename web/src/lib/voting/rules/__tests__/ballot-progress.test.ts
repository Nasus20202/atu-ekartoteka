import { describe, expect, it } from 'vitest';

import { progressOf } from '@/lib/voting/rules/ballot-progress';
import { VoteChoice } from '@/lib/voting/types/voting';

const QUESTIONS = ['q1', 'q2'];

describe('progressOf', () => {
  it('is empty without any answer', () => {
    expect(progressOf({}, QUESTIONS)).toBe('empty');
  });

  it('is partial with some of the answers', () => {
    expect(progressOf({ q1: VoteChoice.FOR }, QUESTIONS)).toBe('partial');
  });

  it('is complete with an answer to every question', () => {
    expect(
      progressOf({ q1: VoteChoice.FOR, q2: VoteChoice.ABSTAIN }, QUESTIONS)
    ).toBe('complete');
  });
});

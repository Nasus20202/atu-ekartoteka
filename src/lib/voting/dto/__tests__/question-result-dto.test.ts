import { describe, expect, it } from 'vitest';

import { toQuestionResults } from '@/lib/voting/dto/question-result-dto';
import { VoteChoice } from '@/lib/voting/types/voting';

const questions = [
  { id: 'q1', position: 0, text: 'Pierwsze' },
  { id: 'q2', position: 1, text: 'Drugie' },
];

describe('toQuestionResults', () => {
  it('folds grouped counts and udziały per question', () => {
    const results = toQuestionResults(
      questions,
      [
        { questionId: 'q1', choice: VoteChoice.FOR, count: 3 },
        { questionId: 'q1', choice: VoteChoice.AGAINST, count: 1 },
        { questionId: 'q2', choice: VoteChoice.ABSTAIN, count: 2 },
      ],
      [
        { questionId: 'q1', choice: VoteChoice.FOR, share: 0.6 },
        { questionId: 'q1', choice: VoteChoice.AGAINST, share: 0.1 },
        { questionId: 'q2', choice: VoteChoice.ABSTAIN, share: 0.2 },
      ],
      1
    );

    expect(results).toEqual([
      {
        questionId: 'q1',
        text: 'Pierwsze',
        counts: { FOR: 3, AGAINST: 1, ABSTAIN: 0 },
        total: 4,
        shares: { FOR: 0.6, AGAINST: 0.1, ABSTAIN: 0 },
        totalShare: 1,
        passed: true,
        canStillPass: true,
      },
      {
        questionId: 'q2',
        text: 'Drugie',
        counts: { FOR: 0, AGAINST: 0, ABSTAIN: 2 },
        total: 2,
        shares: { FOR: 0, AGAINST: 0, ABSTAIN: 0.2 },
        totalShare: 1,
        passed: false,
        canStillPass: true,
      },
    ]);
  });

  it('weighs a vote by udział, not by the number of voters', () => {
    const [result] = toQuestionResults(
      questions,
      [
        { questionId: 'q1', choice: VoteChoice.FOR, count: 2 },
        { questionId: 'q1', choice: VoteChoice.AGAINST, count: 1 },
      ],
      [
        { questionId: 'q1', choice: VoteChoice.FOR, share: 0.2 },
        { questionId: 'q1', choice: VoteChoice.AGAINST, share: 0.4 },
      ],
      1
    );

    expect(result.passed).toBe(false);
  });

  it('does not pass a question with exactly half of the udziały', () => {
    const [result] = toQuestionResults(
      questions,
      [],
      [{ questionId: 'q1', choice: VoteChoice.FOR, share: 0.5 }],
      1
    );

    expect(result.passed).toBe(false);
  });

  it('reports zeros when nobody voted', () => {
    expect(toQuestionResults(questions, [], [], 1)[0]).toMatchObject({
      total: 0,
      passed: false,
    });
  });

  it('knows when a question can no longer reach a majority', () => {
    const [result] = toQuestionResults(
      questions,
      [],
      [
        { questionId: 'q1', choice: VoteChoice.AGAINST, share: 0.4 },
        { questionId: 'q1', choice: VoteChoice.ABSTAIN, share: 0.1 },
      ],
      1
    );

    // At most the other half can vote for it, and half is not a majority
    expect(result).toMatchObject({ passed: false, canStillPass: false });
  });
});

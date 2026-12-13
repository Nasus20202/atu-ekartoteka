import { describe, expect, it } from 'vitest';

import { savedVoteSentence } from '@/lib/voting/rules/voting-wording';

describe('voting sentences', () => {
  it.each([
    [1, 'Zapisaliśmy Twój głos dla 1 lokalu.'],
    [2, 'Zapisaliśmy Twój głos dla 2 lokali.'],
    [5, 'Zapisaliśmy Twój głos dla 5 lokali.'],
  ])('confirms a vote for %i apartments', (count, sentence) => {
    expect(savedVoteSentence(count)).toBe(sentence);
  });
});

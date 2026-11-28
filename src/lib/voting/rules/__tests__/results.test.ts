import { describe, expect, it } from 'vitest';

import {
  canStillPass,
  choicePercent,
  formatApartmentShare,
  formatPercent,
  isMajority,
  QuestionVerdict,
  questionVerdict,
  sharePercent,
  sharesAddUp,
} from '@/lib/voting/rules/results';

describe('choicePercent', () => {
  it('rounds to a whole percent', () => {
    expect(choicePercent(1, 3)).toBe(33);
    expect(choicePercent(2, 3)).toBe(67);
    expect(choicePercent(4, 4)).toBe(100);
  });

  it('is zero when nobody voted', () => {
    expect(choicePercent(0, 0)).toBe(0);
  });
});

describe('sharePercent', () => {
  it('rounds to two decimals', () => {
    expect(sharePercent(1, 3)).toBe(33.33);
    expect(sharePercent(0.0123, 1)).toBe(1.23);
  });

  it('is zero without a total', () => {
    expect(sharePercent(0.2, 0)).toBe(0);
  });
});

describe('isMajority', () => {
  it('needs strictly more than half of the udziały', () => {
    expect(isMajority(0.5001, 1)).toBe(true);
    expect(isMajority(0.5, 1)).toBe(false);
    expect(isMajority(0.49, 1)).toBe(false);
  });

  it('treats a sum that is half up to rounding error as half', () => {
    expect(isMajority(0.1 + 0.2 + 0.2, 1)).toBe(false);
  });

  it('never passes without any udziały', () => {
    expect(isMajority(0, 0)).toBe(false);
  });
});

describe('formatting', () => {
  it('writes percents the Polish way', () => {
    expect(formatPercent(12.5)).toBe('12,5%');
    expect(formatApartmentShare(0.012345)).toBe('1,2345%');
  });

  it('shows a dash for an apartment without udział', () => {
    expect(formatApartmentShare(null)).toBe('—');
  });
});

describe('sharesAddUp', () => {
  it('accepts a sum of one up to rounding error', () => {
    expect(sharesAddUp(1)).toBe(true);
    expect(sharesAddUp(0.99999)).toBe(true);
  });

  it('rejects any other sum', () => {
    expect(sharesAddUp(0.98)).toBe(false);
    expect(sharesAddUp(1.2)).toBe(false);
    expect(sharesAddUp(0)).toBe(false);
  });
});

describe('canStillPass', () => {
  it('needs the missing udział to be able to tip it over half', () => {
    expect(canStillPass(0.3, 0.1, 1)).toBe(true);
    expect(canStillPass(0.4, 0.1, 1)).toBe(false);
    expect(canStillPass(0.6, 0, 1)).toBe(false);
  });
});

describe('questionVerdict', () => {
  const open = { passed: false, canStillPass: true };

  it('carries a question that has a majority, even while the voting runs', () => {
    const won = { passed: true, canStillPass: true };

    expect(questionVerdict(won, false)).toBe(QuestionVerdict.PASSED);
    expect(questionVerdict(won, true)).toBe(QuestionVerdict.PASSED);
  });

  it('keeps a question open until the voting ends or it cannot pass', () => {
    expect(questionVerdict(open, false)).toBe(QuestionVerdict.OPEN);
    expect(questionVerdict(open, true)).toBe(QuestionVerdict.REJECTED);
    expect(questionVerdict({ passed: false, canStillPass: false }, false)).toBe(
      QuestionVerdict.REJECTED
    );
  });
});

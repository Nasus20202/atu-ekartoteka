import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { VotingResults } from '@/components/votings/voting-results';
import { voteChoices } from '@/lib/voting/rules/voting-status';

describe('VotingResults', () => {
  const empty = {
    shares: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
    totalShare: 1,
    passed: false,
    canStillPass: true,
  };

  it('keeps a question open while it can still pass', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided={false}
        withoutShare={0}
        totalShare={1}
        results={[
          {
            ...empty,
            questionId: 'q1',
            text: 'P',
            counts: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
            total: 0,
          },
        ]}
      />
    );

    expect(screen.getByText('W toku')).toBeInTheDocument();
    expect(screen.queryByText('Nieprzyjęta')).not.toBeInTheDocument();
    expect(screen.getByText('Już przyjęte pytania: 0 z 1')).toBeInTheDocument();
  });

  it('carries or rejects a question early once the outcome cannot change', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided={false}
        withoutShare={0}
        totalShare={1}
        results={[
          {
            ...empty,
            questionId: 'q1',
            text: 'Wygrana',
            counts: { FOR: 2, AGAINST: 0, ABSTAIN: 0 },
            total: 2,
            shares: { FOR: 0.6, AGAINST: 0, ABSTAIN: 0 },
            passed: true,
          },
          {
            ...empty,
            questionId: 'q2',
            text: 'Przegrana',
            counts: { FOR: 0, AGAINST: 2, ABSTAIN: 0 },
            total: 2,
            shares: { FOR: 0, AGAINST: 0.6, ABSTAIN: 0 },
            canStillPass: false,
          },
        ]}
      />
    );

    expect(screen.getByText('Przyjęta')).toBeInTheDocument();
    expect(screen.getByText('Nieprzyjęta')).toBeInTheDocument();
    expect(screen.getByText('Już przyjęte pytania: 1 z 2')).toBeInTheDocument();
  });

  it('rejects an open question once the voting is decided', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={0}
        totalShare={1}
        results={[
          {
            ...empty,
            questionId: 'q1',
            text: 'P',
            counts: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
            total: 0,
          },
        ]}
      />
    );

    expect(screen.getByText('Nieprzyjęta')).toBeInTheDocument();
    expect(screen.getByText('Przyjęte pytania: 0 z 1')).toBeInTheDocument();
  });

  it('warns when the udziały do not add up to the whole', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={0}
        totalShare={0.9}
        results={[]}
      />
    );

    expect(
      screen.getByText(/Suma udziałów wspólnoty wynosi 90%/)
    ).toBeVisible();
    expect(screen.getByText(/art\. 23 ust\. 2a/)).toBeVisible();
  });

  it('stays silent about the sum when it is the whole', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={0}
        totalShare={1}
        results={[]}
      />
    );

    expect(screen.queryByText(/Suma udziałów/)).not.toBeInTheDocument();
  });

  it('warns about apartments without a recorded udział', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={2}
        totalShare={1}
        results={[]}
      />
    );

    expect(screen.getByText(/bez wpisanego udziału.*: 2/)).toBeInTheDocument();
  });

  it('shows the udział and the number of apartments for every choice', () => {
    render(
      <VotingResults
        decided
        withoutShare={0}
        totalShare={1}
        choices={voteChoices(true)}
        results={[
          {
            questionId: 'q1',
            text: 'Czy remont?',
            counts: { FOR: 3, AGAINST: 1, ABSTAIN: 0 },
            total: 4,
            shares: { FOR: 0.6, AGAINST: 0.1, ABSTAIN: 0 },
            totalShare: 1,
            passed: true,
            canStillPass: true,
          },
        ]}
      />
    );

    expect(screen.getByText('Czy remont?')).toBeInTheDocument();
    expect(screen.getByText('60% udziałów · lokali: 3')).toBeInTheDocument();
    expect(screen.getByText('10% udziałów · lokali: 1')).toBeInTheDocument();
    expect(screen.getByText('0% udziałów · lokali: 0')).toBeInTheDocument();
    expect(screen.getByText('Przyjęta')).toBeInTheDocument();
    expect(screen.getByText('Oddanych głosów: 4')).toBeInTheDocument();
    expect(
      screen.getByRole('progressbar', { name: 'Za: 60%' })
    ).toHaveAttribute('aria-valuenow', '60');
  });

  it('shows empty bars when nobody voted', () => {
    render(
      <VotingResults
        decided
        withoutShare={0}
        totalShare={1}
        choices={voteChoices(true)}
        results={[
          {
            questionId: 'q1',
            text: 'Pytanie',
            counts: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
            total: 0,
            shares: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
            totalShare: 1,
            passed: false,
            canStillPass: true,
          },
        ]}
      />
    );

    expect(screen.getAllByText('0% udziałów · lokali: 0')).toHaveLength(3);
  });

  it('leaves abstaining out of a voting that blocks it', () => {
    render(
      <VotingResults
        decided
        withoutShare={0}
        totalShare={1}
        choices={voteChoices(false)}
        results={[
          {
            questionId: 'q1',
            text: 'Pytanie',
            counts: { FOR: 1, AGAINST: 0, ABSTAIN: 0 },
            total: 1,
            shares: { FOR: 0.1, AGAINST: 0, ABSTAIN: 0 },
            totalShare: 1,
            passed: false,
            canStillPass: true,
          },
        ]}
      />
    );

    expect(screen.getAllByRole('progressbar')).toHaveLength(2);
    expect(screen.queryByText('Wstrzymał(a) się')).not.toBeInTheDocument();
  });
});

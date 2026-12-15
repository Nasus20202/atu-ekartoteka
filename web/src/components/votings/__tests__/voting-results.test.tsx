import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { VotingResults } from '@/components/votings/voting-results';
import type { QuestionResultDto } from '@/lib/voting/dto/question-result-dto';
import { voteChoices } from '@/lib/voting/rules/voting-status';

function question(
  overrides: Partial<QuestionResultDto> &
    Pick<QuestionResultDto, 'questionId' | 'text'>
): QuestionResultDto {
  return {
    counts: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
    total: 0,
    shares: { FOR: 0, AGAINST: 0, ABSTAIN: 0 },
    totalShare: 1,
    passed: false,
    canStillPass: true,
    verdict: 'OPEN',
    ...overrides,
  };
}

describe('VotingResults', () => {
  it('shows the verdict of each question as the server sent it', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided={false}
        withoutShare={0}
        sharesAddUp
        totalShare={1}
        results={[
          question({ questionId: 'q1', text: 'Wygrana', verdict: 'PASSED' }),
          question({
            questionId: 'q2',
            text: 'Przegrana',
            verdict: 'REJECTED',
          }),
          question({ questionId: 'q3', text: 'Trwa', verdict: 'OPEN' }),
        ]}
      />
    );

    expect(screen.getByText('Przyjęta')).toBeInTheDocument();
    expect(screen.getByText('Nieprzyjęta')).toBeInTheDocument();
    expect(screen.getByText('W toku')).toBeInTheDocument();
  });

  it('shows a verdict that disagrees with the counts, because the server decided it', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided={false}
        withoutShare={0}
        sharesAddUp
        totalShare={1}
        results={[
          question({
            questionId: 'q1',
            text: 'Sprzeczne',
            passed: true,
            verdict: 'REJECTED',
          }),
        ]}
      />
    );

    expect(screen.getByText('Nieprzyjęta')).toBeInTheDocument();
    expect(screen.queryByText('Przyjęta')).not.toBeInTheDocument();
  });

  it('counts the carried questions while the voting runs', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided={false}
        withoutShare={0}
        sharesAddUp
        totalShare={1}
        results={[
          question({ questionId: 'q1', text: 'A', verdict: 'PASSED' }),
          question({ questionId: 'q2', text: 'B', verdict: 'OPEN' }),
        ]}
      />
    );

    expect(screen.getByText('Już przyjęte pytania: 1 z 2')).toBeInTheDocument();
  });

  it('counts the carried questions once the voting is decided', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={0}
        sharesAddUp
        totalShare={1}
        results={[
          question({ questionId: 'q1', text: 'A', verdict: 'PASSED' }),
          question({ questionId: 'q2', text: 'B', verdict: 'REJECTED' }),
        ]}
      />
    );

    expect(screen.getByText('Przyjęte pytania: 1 z 2')).toBeInTheDocument();
  });

  it('warns when the udziały do not add up to the whole', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={0}
        sharesAddUp={false}
        totalShare={0.9}
        results={[]}
      />
    );

    expect(
      screen.getByText(/Suma udziałów wspólnoty wynosi 90%/)
    ).toBeVisible();
    expect(screen.getByText(/art\. 23 ust\. 2a/)).toBeVisible();
  });

  it('stays silent about the sum when the server says it adds up', () => {
    render(
      <VotingResults
        choices={voteChoices(true)}
        decided
        withoutShare={0}
        sharesAddUp
        totalShare={0.9}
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
        sharesAddUp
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
        sharesAddUp
        totalShare={1}
        choices={voteChoices(true)}
        results={[
          question({
            questionId: 'q1',
            text: 'Czy remont?',
            counts: { FOR: 3, AGAINST: 1, ABSTAIN: 0 },
            total: 4,
            shares: { FOR: 0.6, AGAINST: 0.1, ABSTAIN: 0 },
            passed: true,
            verdict: 'PASSED',
          }),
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
        sharesAddUp
        totalShare={1}
        choices={voteChoices(true)}
        results={[question({ questionId: 'q1', text: 'Pytanie' })]}
      />
    );

    expect(screen.getAllByText('0% udziałów · lokali: 0')).toHaveLength(3);
  });

  it('leaves abstaining out of a voting that blocks it', () => {
    render(
      <VotingResults
        decided
        withoutShare={0}
        sharesAddUp
        totalShare={1}
        choices={voteChoices(false)}
        results={[
          question({
            questionId: 'q1',
            text: 'Pytanie',
            counts: { FOR: 1, AGAINST: 0, ABSTAIN: 0 },
            total: 1,
            shares: { FOR: 0.1, AGAINST: 0, ABSTAIN: 0 },
          }),
        ]}
      />
    );

    expect(screen.getAllByRole('progressbar')).toHaveLength(2);
    expect(screen.queryByText('Wstrzymał(a) się')).not.toBeInTheDocument();
  });
});

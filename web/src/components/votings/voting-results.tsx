import { REVEAL_CLASS } from '@/components/layout/reveal';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { CHOICE_STYLES } from '@/components/votings/choice-styles';
import { QuestionVerdictBadge } from '@/components/votings/question-verdict-badge';
import { cn } from '@/lib/shared/utils';
import type { QuestionResultDto } from '@/lib/voting/dto/question-result-dto';
import {
  formatPercent,
  QuestionVerdict,
  sharePercent,
} from '@/lib/voting/rules/results';
import { VOTE_CHOICE_LABELS } from '@/lib/voting/rules/voting-status';
import type { VoteChoice } from '@/lib/voting/types/voting';

interface Props {
  results: QuestionResultDto[];
  choices: VoteChoice[];
  /** The voting is over: an open question is then not carried */
  decided: boolean;
  /** Active apartments without a recorded udział; they weigh nothing */
  withoutShare: number;
  /** The udziały of the association add up to the whole, from the server */
  sharesAddUp: boolean;
  /** Udział of all active apartments, as a ratio of the whole */
  totalShare: number;
}

export function VotingResults({
  results,
  choices,
  decided,
  withoutShare,
  sharesAddUp,
  totalShare,
}: Props) {
  const passed = results.filter(
    (result) => result.verdict === QuestionVerdict.PASSED
  ).length;

  return (
    <div className={cn('space-y-4', REVEAL_CLASS)}>
      <p className="text-sm font-medium">
        {decided ? 'Przyjęte pytania' : 'Już przyjęte pytania'}: {passed} z{' '}
        {results.length}
      </p>
      <p className="text-sm text-muted-foreground">
        Głosy liczone są według udziałów w nieruchomości wspólnej. Uchwała
        zapada, gdy za głosowało ponad 50% udziałów wszystkich lokali.
      </p>
      {!sharesAddUp && (
        <p className="text-sm text-destructive">
          Suma udziałów wspólnoty wynosi {formatPercent(totalShare * 100)}, a
          nie 100%. Według art. 23 ust. 2a ustawy o własności lokali właściciele
          z co najmniej 1/5 udziałów mogą wtedy zażądać głosowania „jeden
          właściciel – jeden głos”.
        </p>
      )}
      {withoutShare > 0 && (
        <p className="text-sm text-destructive">
          Lokale bez wpisanego udziału nie mają wagi głosu: {withoutShare}.
        </p>
      )}
      {results.map((result, index) => (
        <Card key={result.questionId}>
          <CardHeader className="pb-3">
            <CardTitle className="flex items-start justify-between gap-3 text-base">
              <span>
                <span className="mr-2 text-muted-foreground">{index + 1}.</span>
                {result.text}
              </span>
              <QuestionVerdictBadge verdict={result.verdict} />
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {choices.map((choice) => {
              const count = result.counts[choice];
              const percent = sharePercent(
                result.shares[choice],
                result.totalShare
              );

              return (
                <div key={choice} className="space-y-1">
                  <div className="flex justify-between text-sm">
                    <span className="font-medium">
                      {VOTE_CHOICE_LABELS[choice]}
                    </span>
                    <span className="tabular-nums text-muted-foreground">
                      {formatPercent(percent)} udziałów · lokali: {count}
                    </span>
                  </div>
                  <div
                    role="progressbar"
                    aria-label={`${VOTE_CHOICE_LABELS[choice]}: ${formatPercent(percent)}`}
                    aria-valuenow={percent}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    className="h-2.5 overflow-hidden rounded-full bg-muted"
                  >
                    <div
                      className={cn(
                        'h-full rounded-full transition-[width] duration-700 ease-out motion-reduce:transition-none',
                        CHOICE_STYLES[choice].bar
                      )}
                      style={{ width: `${percent}%` }}
                    />
                  </div>
                </div>
              );
            })}
            <p className="pt-1 text-xs text-muted-foreground">
              Oddanych głosów: {result.total}
            </p>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

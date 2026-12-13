import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { ViewTransition } from '@/components/ui/view-transition';
import { ApartmentAnswers } from '@/components/votings/apartment-answers';
import {
  type BallotApartment,
  formatApartmentLabelShare,
  formatTotalShare,
} from '@/components/votings/ballot-apartment';
import { BallotSharedNote } from '@/components/votings/ballot-shared-note';
import type { VotingQuestionDto } from '@/lib/voting/dto/voting-dto';
import type {
  ApartmentProgress,
  DraftAnswers,
} from '@/lib/voting/rules/ballot-progress';
import { formatApartmentShare } from '@/lib/voting/rules/results';
import type { VoteChoice } from '@/lib/voting/types/voting';

const SHARED_ID = 'ballot-shared';
const EVERY_APARTMENT = 'all';

interface Props {
  questions: VotingQuestionDto[];
  choices: VoteChoice[];
  apartments: BallotApartment[];
  severalOwned: boolean;
  /** One set of answers is cast for every apartment */
  shared: boolean;
  answers: DraftAnswers;
  progress: (apartmentId: string) => ApartmentProgress;
  canSubmit: boolean;
  pending: boolean;
  onSharedChange: (shared: boolean) => void;
  onChoose: (
    apartmentId: string,
    questionId: string,
    choice: VoteChoice
  ) => void;
  onChooseAll: (questionId: string, choice: VoteChoice) => void;
  onClear: (apartmentId: string) => void;
  onClearAll: () => void;
  onSubmit: () => void;
}

export function BallotAnswerStep({
  apartments,
  severalOwned,
  shared,
  answers,
  progress,
  canSubmit,
  pending,
  onSharedChange,
  onChoose,
  onChooseAll,
  onClear,
  onClearAll,
  onSubmit,
  ...ballot
}: Props) {
  const several = apartments.length > 1;
  const first = apartments[0];

  return (
    <form
      className="space-y-6"
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit();
      }}
    >
      {several && (
        <div className="space-y-3 rounded-lg bg-muted/50 p-3 text-sm">
          <div className="flex items-center gap-2">
            <Checkbox
              id={SHARED_ID}
              checked={shared}
              disabled={pending}
              onCheckedChange={(checked) => onSharedChange(checked === true)}
            />
            <Label htmlFor={SHARED_ID}>
              Te same odpowiedzi dla wszystkich lokali
            </Label>
          </div>
          <p>
            {shared
              ? 'Jedna odpowiedź zostanie zapisana dla każdego z lokali, z wagą jego udziału.'
              : 'Każdy lokal głosuje osobno. Możesz wypełnić tylko część lokali, a za pozostałe zagłosować później.'}
          </p>
        </div>
      )}
      <ViewTransition view={shared && several ? 'shared' : 'each'}>
        {shared && several ? (
          <div className="space-y-4">
            <BallotSharedNote apartments={apartments} />
            <ApartmentAnswers
              {...ballot}
              id={EVERY_APARTMENT}
              title="Wszystkie lokale"
              detail={`Łączny udział: ${formatTotalShare(apartments)}`}
              answers={answers[first.id] ?? {}}
              unfinished={progress(first.id) === 'partial'}
              disabled={pending}
              onChoose={onChooseAll}
              onClear={onClearAll}
            />
          </div>
        ) : (
          <div className="space-y-6">
            {apartments.map((apartment) => (
              <ApartmentAnswers
                key={apartment.id}
                {...ballot}
                id={apartment.id}
                title={severalOwned ? `Lokal ${apartment.label}` : null}
                detail={
                  severalOwned
                    ? `Udział: ${formatApartmentShare(apartment.share)}`
                    : formatApartmentLabelShare(apartment)
                }
                answers={answers[apartment.id] ?? {}}
                unfinished={several && progress(apartment.id) === 'partial'}
                disabled={pending}
                onChoose={(questionId, choice) =>
                  onChoose(apartment.id, questionId, choice)
                }
                onClear={() => onClear(apartment.id)}
              />
            ))}
          </div>
        )}
      </ViewTransition>
      <Button type="submit" disabled={pending || !canSubmit}>
        Dalej – potwierdź emailem
      </Button>
    </form>
  );
}

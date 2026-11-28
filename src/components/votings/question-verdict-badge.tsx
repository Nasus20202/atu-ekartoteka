import { cn } from '@/lib/shared/utils';
import { QuestionVerdict } from '@/lib/voting/rules/results';

const VERDICTS: Record<QuestionVerdict, { label: string; tone: string }> = {
  [QuestionVerdict.PASSED]: {
    label: 'Przyjęta',
    tone: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
  },
  [QuestionVerdict.REJECTED]: {
    label: 'Nieprzyjęta',
    tone: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
  },
  [QuestionVerdict.OPEN]: {
    label: 'W toku',
    tone: 'bg-muted text-muted-foreground',
  },
};

interface Props {
  verdict: QuestionVerdict;
}

export function QuestionVerdictBadge({ verdict }: Props) {
  const { label, tone } = VERDICTS[verdict];

  return (
    <span
      className={cn(
        'shrink-0 rounded-full px-2.5 py-0.5 text-xs font-semibold',
        tone
      )}
    >
      {label}
    </span>
  );
}

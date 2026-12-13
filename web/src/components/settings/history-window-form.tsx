import { useForm, useStore } from '@tanstack/react-form';

import type { SaveStatus } from '@/components/settings/use-app-settings';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { NumberStepper } from '@/components/ui/number-stepper';
import { SuccessMessage } from '@/components/ui/success-message';
import {
  MAX_TENANT_HISTORY_YEARS_BACK,
  MIN_TENANT_HISTORY_YEARS_BACK,
} from '@/lib/settings/rules/constants';
import {
  readYearsBack,
  YEARS_BACK_INVALID_MESSAGE,
  yearsBackSchema,
} from '@/lib/settings/validation/years-back-schema';
import { getHistoryStartYear } from '@/lib/shared/utils/history-window';

const INPUT_ID = 'tenant-history-years-back';

interface HistoryWindowFormProps {
  savedYearsBack: number;
  saving: boolean;
  status: SaveStatus;
  onEdit: () => void;
  onInvalid: (message: string) => void;
  onSave: (yearsBack: number) => void;
}

function describeVisibleYears(yearsBack: number): string {
  const now = new Date();
  const currentYear = now.getFullYear();
  const startYear = getHistoryStartYear(now, yearsBack);

  return startYear === currentYear
    ? `Mieszkańcy widzą tylko rok ${currentYear}`
    : `Mieszkańcy widzą lata ${startYear}–${currentYear}`;
}

export function HistoryWindowForm({
  savedYearsBack,
  saving,
  status,
  onEdit,
  onInvalid,
  onSave,
}: HistoryWindowFormProps) {
  const form = useForm({
    defaultValues: { yearsBack: String(savedYearsBack) },
    validators: { onSubmit: yearsBackSchema },
    onSubmitInvalid: () => onInvalid(YEARS_BACK_INVALID_MESSAGE),
    onSubmit: ({ value }) => {
      const parsed = readYearsBack(value.yearsBack);
      if (parsed !== null) onSave(parsed);
    },
  });
  const text = useStore(form.store, (state) => state.values.yearsBack);
  const parsed = readYearsBack(text);

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
      noValidate
      className="space-y-4"
    >
      <div className="space-y-2">
        <Label htmlFor={INPUT_ID}>
          Liczba poprzednich lat widocznych dla mieszkańców
        </Label>
        <form.Field name="yearsBack">
          {(field) => (
            <NumberStepper
              id={INPUT_ID}
              value={field.state.value}
              min={MIN_TENANT_HISTORY_YEARS_BACK}
              max={MAX_TENANT_HISTORY_YEARS_BACK}
              onValueChange={(next) => {
                field.handleChange(next);
                onEdit();
              }}
              decrementLabel="Mniej lat"
              incrementLabel="Więcej lat"
            />
          )}
        </form.Field>
        {parsed !== null && (
          <p className="text-sm text-muted-foreground">
            {describeVisibleYears(parsed)}
          </p>
        )}
      </div>

      {status.kind === 'saved' && (
        <SuccessMessage>Zapisano ustawienia</SuccessMessage>
      )}
      {status.kind === 'error' && (
        <Alert variant="destructive">
          <AlertDescription>{status.message}</AlertDescription>
        </Alert>
      )}

      <Button type="submit" disabled={saving || parsed === savedYearsBack}>
        {saving ? 'Zapisywanie...' : 'Zapisz'}
      </Button>
    </form>
  );
}

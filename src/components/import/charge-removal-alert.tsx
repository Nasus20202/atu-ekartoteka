import { ShieldAlert } from 'lucide-react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { chargeRemovalShare } from '@/lib/import/rules/charge-removal';
import type { ChargeRemoval } from '@/lib/import/types/import-result';
import { CHARGE_FORMS, formatCountPl } from '@/lib/shared/utils/pluralize';

const PERCENT = 100;

interface Props {
  removal: ChargeRemoval;
  busy: boolean;
  onConfirm: () => void;
}

export function ChargeRemovalAlert({ removal, busy, onConfirm }: Props) {
  const { removed, kept } = removal;
  const percent = Math.round(chargeRemovalShare(removal) * PERCENT);

  return (
    <Alert variant="destructive" className="mb-4">
      <ShieldAlert className="h-4 w-4" />
      <AlertTitle>
        Import wstrzymany: wspólnota nie została zmieniona
      </AlertTitle>
      <AlertDescription className="space-y-3">
        <p>
          Import usunąłby{' '}
          <strong>
            {removed} z {removed + kept} naliczeń ({percent}%)
          </strong>
          , bo nie ma ich w nal_czynsz.txt. Tak duże usunięcie może oznaczać, że
          plik jest ucięty albo pochodzi z innego okresu. Sprawdź plik; jeśli
          usunięcie jest zamierzone, zaimportuj ponownie.
        </p>
        <Button
          variant="destructive"
          size="sm"
          className="h-auto w-full whitespace-normal py-2 text-center sm:w-auto"
          disabled={busy}
          onClick={onConfirm}
        >
          Zaimportuj ponownie z usunięciem{' '}
          {formatCountPl(removed, CHARGE_FORMS)}
        </Button>
      </AlertDescription>
    </Alert>
  );
}

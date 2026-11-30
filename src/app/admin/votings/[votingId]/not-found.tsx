import { Vote } from 'lucide-react';
import Link from 'next/link';

import { StatusCard } from '@/components/errors/status-card';
import { Button } from '@/components/ui/button';

export default function NotFound() {
  return (
    <StatusCard
      icon={Vote}
      title="Głosowanie nie znalezione"
      actions={
        <Button asChild>
          <Link href="/admin/votings">Powrót do głosowań</Link>
        </Button>
      }
    >
      <p>
        Nie ma takiego głosowania. Sprawdź adres lub wróć do listy głosowań
        wspólnot.
      </p>
    </StatusCard>
  );
}

import { Home } from 'lucide-react';

import { StatusCard } from '@/components/errors/status-card';
import { Button } from '@/components/ui/button';
import { Link } from '@/platform/router/link';

export default function NotFound() {
  return (
    <StatusCard
      icon={Home}
      title="Mieszkanie nie znalezione"
      actions={
        <Button asChild>
          <Link href="/admin/apartments">Powrót do mieszkań</Link>
        </Button>
      }
    >
      <p>To mieszkanie nie istnieje lub zostało usunięte.</p>
    </StatusCard>
  );
}

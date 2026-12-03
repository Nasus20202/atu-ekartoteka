import type { EntityStats } from '@/components/import/types';
import { cn } from '@/lib/shared/utils';

interface EntityStatsSectionProps {
  stats: EntityStats;
  title: string;
  thirdLabel: string;
  thirdValueClassName: string;
  thirdValue: number;
  // Records the import deleted; the cell appears only when there were some
  removed?: number;
}

export function EntityStatsSection({
  stats,
  title,
  thirdLabel,
  thirdValueClassName,
  thirdValue,
  removed = 0,
}: EntityStatsSectionProps) {
  return (
    <div className="mb-6">
      <h3 className="mb-3 text-sm font-semibold text-muted-foreground">
        {title}
      </h3>
      <div
        className={cn(
          'grid gap-4 sm:grid-cols-2',
          removed > 0 ? 'lg:grid-cols-5' : 'lg:grid-cols-4'
        )}
      >
        <div className="rounded-lg border p-4">
          <div className="text-2xl font-bold text-green-600 dark:text-green-400">
            {stats.created}
          </div>
          <p className="text-sm text-muted-foreground">Utworzonych</p>
        </div>

        <div className="rounded-lg border p-4">
          <div className="text-2xl font-bold text-blue-600 dark:text-blue-400">
            {stats.updated}
          </div>
          <p className="text-sm text-muted-foreground">Zaktualizowanych</p>
        </div>

        {removed > 0 && (
          <div className="rounded-lg border p-4">
            <div className="text-2xl font-bold text-red-600 dark:text-red-400">
              {removed}
            </div>
            <p className="text-sm text-muted-foreground">Usuniętych</p>
          </div>
        )}

        <div className="rounded-lg border p-4">
          <div className={thirdValueClassName}>{thirdValue}</div>
          <p className="text-sm text-muted-foreground">{thirdLabel}</p>
        </div>

        <div className="rounded-lg border p-4">
          <div className="text-2xl font-bold">{stats.total}</div>
          <p className="text-sm text-muted-foreground">Razem w pliku</p>
        </div>
      </div>
    </div>
  );
}

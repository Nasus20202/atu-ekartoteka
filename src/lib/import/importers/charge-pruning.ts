import { NalCzynszEntry } from '@/lib/import/parsers/nal-czynsz-parser';
import { IMPORT_PRUNE_PAIR_BATCH_SIZE } from '@/lib/import/rules/constants';
import { processInBatches } from '@/lib/import/rules/utils';
import { TransactionClient } from '@/lib/import/types/import-context';
import { EntityStats } from '@/lib/import/types/import-result';
import type { ImportWarning } from '@/lib/import/types/import-warning';

export interface FileCharge {
  entry: NalCzynszEntry;
  apartmentId: string;
}

interface StaleCharge {
  id: string;
  apartmentId: string;
  period: string;
  externalLineNo: number;
  description: string;
  totalAmount: { toFixed(digits: number): string };
}

interface ChargePair {
  apartmentId: string;
  apartmentExternalId: string;
  period: string;
  lines: number[];
}

/** Groups the file's lines by apartment and period, the scope pruning may touch. */
function pairsOf(charges: FileCharge[]): ChargePair[] {
  const pairs = new Map<string, ChargePair>();
  for (const { entry, apartmentId } of charges) {
    const key = `${apartmentId}|${entry.period}`;
    const pair = pairs.get(key) ?? {
      apartmentId,
      apartmentExternalId: entry.apartmentExternalId,
      period: entry.period,
      lines: [],
    };
    pair.lines.push(entry.lineNo);
    pairs.set(key, pair);
  }
  return Array.from(pairs.values());
}

/**
 * Deletes the charges of every apartment and period in the file whose line is
 * no longer in it, and reports each one. Other periods and apartments are left
 * alone, because the file is not guaranteed to be a complete export.
 */
export async function pruneStaleCharges(
  tx: TransactionClient,
  charges: FileCharge[],
  stats: EntityStats,
  warnings: ImportWarning[]
): Promise<void> {
  const pairs = pairsOf(charges);
  const externalIds = new Map(
    pairs.map((pair) => [pair.apartmentId, pair.apartmentExternalId])
  );

  await processInBatches(pairs, IMPORT_PRUNE_PAIR_BATCH_SIZE, async (batch) => {
    const stale = await tx.charge.findMany({
      where: {
        OR: batch.map(({ apartmentId, period, lines }) => ({
          apartmentId,
          period,
          externalLineNo: { notIn: lines },
        })),
      },
      select: {
        id: true,
        apartmentId: true,
        period: true,
        externalLineNo: true,
        description: true,
        totalAmount: true,
      },
    });
    if (stale.length === 0) return;

    await tx.charge.deleteMany({
      where: { id: { in: stale.map(({ id }: StaleCharge) => id) } },
    });
    stats.deleted += stale.length;

    for (const charge of stale as StaleCharge[]) {
      warnings.push({
        kind: 'charges-removed',
        apartmentExternalId: externalIds.get(charge.apartmentId) ?? '',
        period: charge.period,
        lineNo: charge.externalLineNo,
        message:
          `Usunięto naliczenie „${charge.description}” ` +
          `(kwota ${charge.totalAmount.toFixed(2)}): brak w nal_czynsz.txt`,
      });
    }
  });
}

import {
  groupByKind,
  type IssueGroupInfo,
} from '@/components/import/issue-groups';
import type {
  ImportWarning,
  ImportWarningKind,
} from '@/lib/import/types/import-warning';
import { CHARGE_FORMS, formatCountPl } from '@/lib/shared/utils/pluralize';

type WarningSummary = (warnings: ImportWarning[]) => string[];

// Insertion order is the display order of the groups
export const WARNING_GROUPS: Record<ImportWarningKind, IssueGroupInfo> = {
  'charges-mismatch': {
    title: 'Naliczenia a wpłaty',
    description:
      'Suma naliczeń z nal_czynsz.txt nie zgadza się z naliczeniami miesięcznymi z wplaty.txt. Aplikacja używa sum naliczeń, więc wartości z wpłat są pomijane.',
  },
  'opening-balance-file': {
    title: 'Saldo otwarcia a zamknięcie z pliku',
    description:
      'Saldo otwarcia roku nie zgadza się z saldem zamknięcia poprzedniego roku z pliku.',
  },
  'opening-balance-calculated': {
    title: 'Saldo otwarcia a wyliczone saldo',
    description:
      'Saldo otwarcia roku nie zgadza się z saldem zamknięcia poprzedniego roku wyliczonym z naliczeń.',
  },
  'line-total': {
    title: 'Kwoty linii naliczeń',
    description:
      'Kwota linii w nal_czynsz.txt nie równa się ilości pomnożonej przez cenę jednostkową.',
  },
  'charges-removed': {
    title: 'Usunięte naliczenia',
    description:
      'Tych naliczeń nie ma już w nal_czynsz.txt, więc zostały usunięte z bazy. Dotyczy tylko lokali i okresów, które występują w pliku.',
  },
  'skipped-records': {
    title: 'Pominięte rekordy',
    description:
      'Rekordy właścicieli i lokali, których nie ma w lok.txt ani w bazie, nie zostały zaimportowane.',
  },
};

function summarizeChargesMismatch(warnings: ImportWarning[]): string[] {
  const years = new Map<
    number,
    { apartments: number; differing: number; explained: number }
  >();

  for (const { year, months } of warnings) {
    if (year === undefined || months === undefined) continue;
    const current = years.get(year) ?? {
      apartments: 0,
      differing: 0,
      explained: 0,
    };
    years.set(year, {
      apartments: current.apartments + 1,
      differing: current.differing + months.differing,
      explained: current.explained + months.explainedBySettlement,
    });
  }

  return Array.from(years)
    .sort(([a], [b]) => a - b)
    .map(
      ([year, { apartments, differing, explained }]) =>
        `Rok ${year} (${apartments} lok.): ${differing} mies. z różnicą — ` +
        `${explained} równa wyrównaniom, ${differing - explained} poza wyrównaniami`
    );
}

function summarizeChargesRemoved(warnings: ImportWarning[]): string[] {
  const apartments = new Set(warnings.map((w) => w.apartmentExternalId)).size;
  return [
    `Łącznie usunięto ${formatCountPl(warnings.length, CHARGE_FORMS)} w ${apartments} lok.`,
  ];
}

const WARNING_SUMMARIES: Partial<Record<ImportWarningKind, WarningSummary>> = {
  'charges-mismatch': summarizeChargesMismatch,
  'charges-removed': summarizeChargesRemoved,
};

export function groupWarnings(warnings: ImportWarning[]) {
  return groupByKind(warnings, WARNING_GROUPS).map((group) => ({
    ...group,
    summary: WARNING_SUMMARIES[group.kind]?.(group.items),
  }));
}

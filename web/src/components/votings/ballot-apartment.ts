import { formatApartmentShare } from '@/lib/voting/rules/results';

/** An apartment of the voter that can still vote. */
export interface BallotApartment {
  id: string;
  label: string;
  /** Udział as a ratio of the whole; null when not recorded */
  share: number | null;
}

export function formatApartmentLabelShare(apartment: BallotApartment): string {
  return `Lokal ${apartment.label} – udział ${formatApartmentShare(apartment.share)}`;
}

/** The udział of all the given apartments together, as a percent text. */
export function formatTotalShare(apartments: BallotApartment[]): string {
  const total = apartments.reduce(
    (sum, apartment) => sum + (apartment.share ?? 0),
    0
  );

  return formatApartmentShare(total);
}

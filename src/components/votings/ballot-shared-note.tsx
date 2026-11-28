import {
  type BallotApartment,
  formatApartmentLabelShare,
} from '@/components/votings/ballot-apartment';

interface Props {
  apartments: BallotApartment[];
}

/** Lists the apartments one shared set of answers is cast for. */
export function BallotSharedNote({ apartments }: Props) {
  return (
    <ul aria-label="Lokale objęte odpowiedziami" className="text-sm">
      {apartments.map((apartment) => (
        <li key={apartment.id}>{formatApartmentLabelShare(apartment)}</li>
      ))}
    </ul>
  );
}

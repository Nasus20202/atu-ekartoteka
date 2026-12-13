import { HoaApartmentsContent } from '@/components/apartments/hoa-apartments-content';
import { REVEAL_CLASS } from '@/components/layout/reveal';

/** The HOA apartments list of the address; the content owns its loading state. */
export function HoaApartmentsSection({ hoaId }: { hoaId: string }) {
  return (
    <div className={REVEAL_CLASS}>
      <HoaApartmentsContent hoaId={hoaId} />
    </div>
  );
}

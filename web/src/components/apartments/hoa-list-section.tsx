import { HoaListContent } from '@/components/apartments/hoa-list-content';
import { REVEAL_CLASS } from '@/components/layout/reveal';

/** The HOA list behind its reveal animation; the content owns loading. */
export function HoaListSection() {
  return (
    <div className={REVEAL_CLASS}>
      <HoaListContent />
    </div>
  );
}

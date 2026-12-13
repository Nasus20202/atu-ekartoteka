import { ApartmentDetailsContent } from '@/components/apartments/apartment-details-content';
import { ApartmentDetailsSkeleton } from '@/components/apartments/apartment-list-skeleton';
import { useApartmentDetail } from '@/components/apartments/use-apartment-detail';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { AdminSettlementsCard } from '@/components/settlements/admin-settlements-card';
import { ViewTransition } from '@/components/ui/view-transition';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';

/** The admin apartment detail behind its own skeleton. */
export function ApartmentDetailsSection() {
  const { apartment, settlements, isLoading } = useApartmentDetail();

  if (isLoading || !apartment) {
    return <ApartmentDetailsSkeleton />;
  }

  const hasSettlements =
    settlements !== undefined &&
    (settlements.utilityPeriods.length > 0 ||
      settlements.annualPeriods.length > 0);

  return (
    <div className={REVEAL_CLASS}>
      <ViewTransition view={apartment.id}>
        <ApartmentDetailsContent
          apartmentId={apartment.id}
          initialApartment={apartment}
          settlements={
            hasSettlements && settlements ? (
              <AdminSettlementsCard
                data={settlements}
                apartmentLabel={formatApartmentLabel(apartment)}
                hoaName={apartment.homeownersAssociation.name}
              />
            ) : undefined
          }
        />
      </ViewTransition>
    </div>
  );
}

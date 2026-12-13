/** An apartment and its HOA as the browser receives them; dates are ISO strings. */
interface HomeownersAssociation {
  id: string;
  name: string;
  header?: string | null;
  footer?: string | null;
}

export interface Apartment {
  id: string;
  homeownersAssociationId?: string;
  externalOwnerId?: string;
  externalApartmentId?: string;
  owner: string | null;
  email?: string | null;
  address: string | null;
  building: string | null;
  number: string;
  postalCode: string | null;
  city: string | null;
  shareNumerator?: number | null;
  shareDenominator?: number | null;
  shareRatio: number | null;
  validFrom?: string | null;
  validTo?: string | null;
  isActive?: boolean;
  userId?: string | null;
  createdAt?: string;
  updatedAt?: string;
  homeownersAssociation?: HomeownersAssociation | null;
}

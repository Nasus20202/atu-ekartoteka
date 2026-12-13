// Copy of the response types in src/lib/admin/dto/database-stats-dto.ts.
// The visual specs type the bodies they fake with them.

/** Totals of one data type. Dates are ISO strings, null when the type has none. */
export interface DataTypeStatsDto {
  count: number;
  rangeFrom: string | null;
  rangeTo: string | null;
  lastChangedAt: string | null;
}

export interface ApartmentStatsDto extends DataTypeStatsDto {
  active: number;
}

export interface DatabaseStatsDto {
  hoa: DataTypeStatsDto;
  apartments: ApartmentStatsDto;
  users: DataTypeStatsDto;
  charges: DataTypeStatsDto;
  notifications: DataTypeStatsDto;
  payments: DataTypeStatsDto;
  utilitySettlements: DataTypeStatsDto;
  meterReadings: DataTypeStatsDto;
  annualSettlements: DataTypeStatsDto;
}

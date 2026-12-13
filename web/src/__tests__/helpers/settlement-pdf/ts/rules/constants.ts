/** Kind of a stored utility settlement line. */
export const UtilitySettlementLineKind = {
  ADVANCE: 'ADVANCE',
  CONSUMPTION: 'CONSUMPTION',
} as const;

export type UtilitySettlementLineKind =
  (typeof UtilitySettlementLineKind)[keyof typeof UtilitySettlementLineKind];

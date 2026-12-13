export interface EntityStats {
  created: number;
  updated: number;
  skipped: number;
  deleted: number;
  total: number;
}

/** Charges an import would delete from one HOA, and the ones the file keeps. */
export interface ChargeRemoval {
  removed: number;
  kept: number;
}

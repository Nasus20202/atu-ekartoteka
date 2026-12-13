import type { AssociationStatsDto } from '@/lib/admin/dto/association-stats-dto';

export type {
  ImportResponseDto as ImportResponse,
  ImportResultDto as ImportResult,
} from '@/lib/import/dto/import-dto';
export type { EntityStats } from '@/lib/import/types/import-result';

/** The per-association totals of the import page, loaded when the section is first opened. */
export interface AssociationStatsState {
  items: AssociationStatsDto[] | null;
  loading: boolean;
  failed: boolean;
  request: () => void;
}

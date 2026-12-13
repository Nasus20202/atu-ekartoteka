import { z } from 'zod';

import {
  MAX_TENANT_HISTORY_YEARS_BACK,
  MIN_TENANT_HISTORY_YEARS_BACK,
} from '@/lib/settings/rules/constants';

export const YEARS_BACK_INVALID_MESSAGE = `Podaj liczbę całkowitą od ${MIN_TENANT_HISTORY_YEARS_BACK} do ${MAX_TENANT_HISTORY_YEARS_BACK}`;

/** The stepper's text: whole digits, between the minimum and the maximum. */
export const yearsBackSchema = z.object({
  yearsBack: z
    .string()
    .trim()
    .regex(/^\d+$/, YEARS_BACK_INVALID_MESSAGE)
    .transform(Number)
    .pipe(
      z
        .number()
        .min(MIN_TENANT_HISTORY_YEARS_BACK, YEARS_BACK_INVALID_MESSAGE)
        .max(MAX_TENANT_HISTORY_YEARS_BACK, YEARS_BACK_INVALID_MESSAGE)
    ),
});

/** The number typed into the stepper, or null while it is not a valid choice. */
export function readYearsBack(text: string): number | null {
  const result = yearsBackSchema.safeParse({ yearsBack: text });
  return result.success ? result.data.yearsBack : null;
}

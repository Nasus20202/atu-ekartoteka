import type { components } from '@/platform/api/schema';

/** A payment as the browser receives it: amounts are decimal strings and each month is one array item, January first. */
export type Payment = components['schemas']['Payments'];

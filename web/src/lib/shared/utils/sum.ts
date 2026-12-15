import { Decimal as DecimalJs } from 'decimal.js';

import {
  type Decimal,
  type DecimalLike,
  toDecimal,
} from '@/lib/shared/utils/decimal';

export function sumDecimals(values: readonly DecimalLike[]): Decimal {
  return values.reduce<Decimal>(
    (sum, value) => sum.plus(toDecimal(value)),
    new DecimalJs(0)
  );
}

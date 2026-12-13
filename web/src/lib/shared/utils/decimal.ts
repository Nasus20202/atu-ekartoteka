import { Decimal as DecimalJs } from 'decimal.js';

export type Decimal = DecimalJs;
export type DecimalLike = Decimal | number | string;

export function toDecimal(value: DecimalLike): Decimal {
  if (DecimalJs.isDecimal(value)) {
    return value;
  }

  return new DecimalJs(value);
}

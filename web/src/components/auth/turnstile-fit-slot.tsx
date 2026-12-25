import type { ReactNode } from 'react';

import {
  TURNSTILE_HEIGHT,
  type TurnstileFit,
} from '@/components/auth/use-turnstile-fit';

interface Props {
  slotRef: (node: HTMLDivElement | null) => void;
  fit: TurnstileFit;
  children: ReactNode;
}

/**
 * Reserves the widget's height and matches its width to the form controls.
 * Turnstile never renders narrower than its minimum width, so on narrow
 * screens the widget is scaled down from its top left corner. The widget
 * box is absolutely positioned: its layout width must not prop up the
 * min-content width of the card, or the fit measurement feeds back into
 * the card width and locks in any transient overflow.
 */
export function TurnstileFitSlot({ slotRef, fit, children }: Props) {
  return (
    <div
      ref={slotRef}
      className="relative w-full"
      style={{ height: fit.height }}
    >
      <div
        className="absolute left-0 top-0 origin-top-left"
        style={{
          width: fit.width,
          height: TURNSTILE_HEIGHT,
          transform: `scale(${fit.scale})`,
        }}
      >
        {children}
      </div>
    </div>
  );
}

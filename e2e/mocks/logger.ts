import pino from 'pino';

import { LOG_LEVEL } from './constants';

// JSON lines with a textual `level` and a `name`, like the app's log output
const root = pino({
  level: LOG_LEVEL,
  formatters: {
    level: (label: string) => ({ level: label }),
  },
});

export function createMockLogger(name: string) {
  return root.child({ name });
}

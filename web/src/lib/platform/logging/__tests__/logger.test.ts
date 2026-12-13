import { describe, expect, it } from 'vitest';

import { logger } from '@/lib/platform/logging/logger';

describe('logger', () => {
  it('is silent in tests', () => {
    expect(logger.level).toBe('silent');
    expect(() => logger.error({ error: new Error('boom') }, 'x')).not.toThrow();
  });

  it('creates child loggers with a context', () => {
    const child = logger.child({ context: 'auth' });

    expect(child.bindings()).toMatchObject({ context: 'auth' });
  });
});

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { REDACTED_VALUE } from '@/lib/platform/logging/redact';

async function loadLogger(mode: string) {
  vi.resetModules();
  vi.stubEnv('MODE', mode);
  const { logger } = await import('@/lib/platform/logging/logger');
  return logger;
}

describe('logger', () => {
  beforeEach(() => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    vi.spyOn(console, 'info').mockImplementation(() => {});
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.restoreAllMocks();
  });

  it('is silent in tests', async () => {
    const logger = await loadLogger('test');

    logger.error({ error: new Error('boom') }, 'Failed');

    expect(console.error).not.toHaveBeenCalled();
  });

  it('writes the message with the fields to the console', async () => {
    const logger = await loadLogger('production');

    logger.warn({ userId: 'u1' }, 'Slow response');

    expect(console.warn).toHaveBeenCalledWith('Slow response', {
      userId: 'u1',
    });
  });

  it('redacts personal data at the top level and one level down', async () => {
    const logger = await loadLogger('production');

    logger.info(
      {
        email: 'jan@example.test',
        token: 'secret',
        nested: { password: 'hunter2', name: 'Jan' },
        deeper: { nested: { password: 'kept-by-design' } },
      },
      'Signed in'
    );

    expect(console.info).toHaveBeenCalledWith('Signed in', {
      email: REDACTED_VALUE,
      token: REDACTED_VALUE,
      nested: { password: REDACTED_VALUE, name: REDACTED_VALUE },
      deeper: { nested: { password: 'kept-by-design' } },
    });
  });

  it('reduces an error field to its serialized form', async () => {
    const logger = await loadLogger('production');

    logger.error({ error: new Error('boom') }, 'Failed');

    const [, fields] = vi.mocked(console.error).mock.calls[0];
    expect(fields).toMatchObject({ error: { name: 'Error', message: 'boom' } });
  });

  it('skips debug output outside development', async () => {
    const logger = await loadLogger('production');

    logger.debug({ step: 1 }, 'Detail');

    expect(console.error).not.toHaveBeenCalled();
    expect(console.warn).not.toHaveBeenCalled();
    expect(console.info).not.toHaveBeenCalled();
  });
});

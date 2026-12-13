import { describe, expect, it } from 'vitest';

import { serializeError } from '@/lib/platform/logging/serialize-error';

describe('serializeError', () => {
  it('keeps the code of a coded error and redacts its message', () => {
    const error = Object.assign(
      new Error('Request failed for canary@example.com'),
      { code: 'P2002' }
    );

    const result = serializeError(error);

    expect(result).toEqual({
      name: 'Error',
      code: 'P2002',
      message: 'Request failed for [redacted-email]',
    });
    expect(JSON.stringify(result)).not.toContain('canary');
  });

  it('redacts addresses in a transport error message', () => {
    const error = Object.assign(
      new Error('No recipients: canary@example.com'),
      {
        code: 'EENVELOPE',
      }
    );

    expect(serializeError(error)).toEqual({
      name: 'Error',
      code: 'EENVELOPE',
      message: 'No recipients: [redacted-email]',
    });
  });

  it('truncates a long message', () => {
    const result = serializeError(new Error('x'.repeat(500)));

    expect(result.message).toHaveLength(301);
    expect(result.message.endsWith('…')).toBe(true);
  });

  it('does not expose the value of a thrown non-error', () => {
    expect(serializeError('canary@example.com')).toEqual({
      name: 'NonError',
      message: 'string',
    });
  });
});

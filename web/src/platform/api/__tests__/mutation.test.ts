import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  ERROR_CODE_MESSAGES,
  type ErrorCode,
} from '@/platform/api/error-codes';
import { sendMutation, sendResultMutation } from '@/platform/api/mutation';

const respond = (status: number, body?: unknown) =>
  vi
    .mocked(fetch)
    .mockResolvedValue(
      new Response(body === undefined ? null : JSON.stringify(body), { status })
    );

describe('sendMutation', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  it('sends the method and a JSON body', async () => {
    respond(200, { id: 'h1' });

    const result = await sendMutation<{ id: string }>(
      'PATCH',
      '/api/admin/hoas/h1',
      { name: 'Nowa' }
    );

    expect(result).toEqual({ ok: true, data: { id: 'h1' } });
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(request.url).toContain('/api/admin/hoas/h1');
    expect(request.method).toBe('PATCH');
    expect(await request.clone().text()).toBe(JSON.stringify({ name: 'Nowa' }));
  });

  it('sends no body and no content type without one', async () => {
    respond(200);

    const result = await sendMutation('DELETE', '/api/x');

    expect(result).toEqual({ ok: true, data: undefined });
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(request.url).toContain('/api/x');
    expect(request.method).toBe('DELETE');
    expect(await request.clone().text()).toBe('');
  });

  it.each([
    [400, 'invalid'],
    [401, 'unauthenticated'],
    [403, 'forbidden'],
    [404, 'not-found'],
    [500, 'failed'],
    [502, 'failed'],
  ])('maps status %i to the code %s', async (status, code) => {
    respond(status, { message: 'Something broke' });

    await expect(sendMutation('POST', '/api/x')).resolves.toEqual({
      ok: false,
      error: ERROR_CODE_MESSAGES[code as ErrorCode],
      code,
    });
  });

  it('prefers the code of the body over the status', async () => {
    respond(400, { message: 'Brak', code: 'not-found' });

    await expect(sendMutation('POST', '/api/x')).resolves.toEqual({
      ok: false,
      error: 'Nie znaleziono podanych informacji.',
      code: 'not-found',
    });
  });

  it('ignores an unknown code and a body that is not JSON', async () => {
    respond(400, { message: '', code: 'strange' });
    await expect(sendMutation('POST', '/api/x')).resolves.toEqual({
      ok: false,
      error: 'Wystąpił błąd',
      code: 'invalid',
    });

    vi.mocked(fetch).mockResolvedValue(
      new Response('<html>Bad gateway</html>', { status: 502 })
    );
    await expect(sendMutation('POST', '/api/x')).resolves.toEqual({
      ok: false,
      error: 'Wystąpił błąd',
      code: 'failed',
    });
  });

  it('rejects only when the request got no answer', async () => {
    vi.mocked(fetch).mockRejectedValue(new TypeError('Failed to fetch'));

    await expect(sendMutation('POST', '/api/x')).rejects.toThrow(
      'Failed to fetch'
    );
  });
});

describe('sendResultMutation', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  it('returns the result object of a 200 answer, also a failure', async () => {
    respond(200, { ok: false, error: 'Nieprawidłowy token', code: 'invalid' });

    await expect(
      sendResultMutation('POST', '/verify-email', {
        token: 't',
      })
    ).resolves.toEqual({
      ok: false,
      error: 'Nieprawidłowy token',
      code: 'invalid',
    });
  });

  it('returns the data of a success', async () => {
    respond(200, { ok: true, data: { email: 'a@b.pl' } });

    await expect(
      sendResultMutation('POST', '/api/auth/register', {})
    ).resolves.toEqual({
      ok: true,
      data: { email: 'a@b.pl' },
    });
  });

  it('treats an error status or a foreign body as a failure', async () => {
    respond(429, { message: 'Too many attempts', code: 'failed' });
    await expect(
      sendResultMutation('POST', '/api/auth/register', {})
    ).resolves.toEqual({
      ok: false,
      error: 'Wystąpił błąd. Spróbuj ponownie za chwilę.',
      code: 'failed',
    });

    respond(200, { something: 'else' });
    await expect(
      sendResultMutation('POST', '/api/auth/register', {})
    ).resolves.toEqual({
      ok: false,
      error: 'Wystąpił błąd',
      code: 'failed',
    });
  });
});

describe('values without a value', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  it('never sends undefined or null as words', async () => {
    respond(200, {});

    await sendMutation('POST', '/api/x', {
      name: 'Anna',
      note: undefined,
      apartmentId: null,
    });

    const body = await (vi.mocked(fetch).mock.calls[0][0] as Request)
      .clone()
      .text();
    expect(body).toBe('{"name":"Anna","apartmentId":null}');
    expect(body).not.toContain('"null"');
    expect(body).not.toContain('undefined');
  });
});

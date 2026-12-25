import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  confirmTotp,
  disableTotp,
  regenerateRecoveryCodes,
  setupTotp,
} from '@/mutations/account/totp';

function respond(status: number, body: unknown) {
  vi.mocked(fetch).mockResolvedValue(
    new Response(JSON.stringify(body), { status })
  );
}

/** The last request the generated client sent, as method + path + body. */
async function lastRequest() {
  const request = vi.mocked(fetch).mock.calls.at(-1)?.[0] as Request;
  const text = await request.clone().text();
  return {
    method: request.method,
    path: new URL(request.url).pathname,
    body: text ? JSON.parse(text) : null,
  };
}

describe('totp mutations', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  it('starts enrollment with a POST to the setup endpoint', async () => {
    respond(200, {
      secret: 'JBSWY3DPEHPK3PXP',
      provisioningUri: 'otpauth://totp/x?secret=JBSWY3DPEHPK3PXP',
      recoveryCodes: ['AAAA-BBBB-CCCC'],
    });

    const result = await setupTotp();

    expect(result.ok).toBe(true);
    expect(await lastRequest()).toEqual({
      method: 'POST',
      path: '/api/account/totp/setup',
      body: null,
    });
  });

  it('confirms enrollment with the code and the setup recovery codes', async () => {
    respond(200, { recoveryCodes: ['AAAA-BBBB-CCCC'] });

    const result = await confirmTotp('123456', ['ABCD-EFGH-IJKL']);

    expect(result.ok).toBe(true);
    expect(await lastRequest()).toEqual({
      method: 'POST',
      path: '/api/account/totp/confirm',
      body: { code: '123456', recoveryCodes: ['ABCD-EFGH-IJKL'] },
    });
  });

  it('disables 2FA with the current code', async () => {
    respond(200, { ok: true });

    const result = await disableTotp('123456');

    expect(result.ok).toBe(true);
    expect(await lastRequest()).toEqual({
      method: 'POST',
      path: '/api/account/totp/disable',
      body: { code: '123456' },
    });
  });

  it('regenerates the recovery codes with the current code', async () => {
    respond(200, { recoveryCodes: ['DDDD-EEEE-FFFF'] });

    const result = await regenerateRecoveryCodes('123456');

    expect(result.ok).toBe(true);
    expect(await lastRequest()).toEqual({
      method: 'POST',
      path: '/api/account/totp/recovery-codes',
      body: { code: '123456' },
    });
  });

  it('translates a refusal instead of rejecting', async () => {
    respond(400, { message: 'Invalid TOTP code', code: 'invalid' });

    await expect(confirmTotp('000000', [])).resolves.toMatchObject({
      ok: false,
      code: 'invalid',
    });
  });
});

import { beforeEach, describe, expect, it, vi } from 'vitest';

import { updateSettings } from '@/mutations/settings/settings';

function respond(status: number, body: unknown) {
  vi.mocked(fetch).mockResolvedValue(
    new Response(JSON.stringify(body), { status })
  );
}

describe('updateSettings', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  it('patches the settings and returns the stored values', async () => {
    respond(200, { tenantHistoryYearsBack: 5 });

    await expect(
      updateSettings({ tenantHistoryYearsBack: 5 })
    ).resolves.toEqual({ ok: true, data: { tenantHistoryYearsBack: 5 } });
    const request = vi.mocked(fetch).mock.calls[0]?.[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/settings');
    expect(request.method).toBe('PATCH');
    expect(await request.clone().text()).toBe(
      JSON.stringify({ tenantHistoryYearsBack: 5 })
    );
  });

  it('translates an English refusal instead of rejecting', async () => {
    respond(400, { message: 'Invalid settings', code: 'invalid' });

    await expect(updateSettings({})).resolves.toEqual({
      ok: false,
      error: 'Nieprawidłowe ustawienia',
      code: 'invalid',
    });
  });
});

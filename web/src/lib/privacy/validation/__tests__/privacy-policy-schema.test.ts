import { describe, expect, it } from 'vitest';

import { privacyPolicySchema } from '@/lib/privacy/validation/privacy-policy-schema';

describe('privacyPolicySchema', () => {
  it('accepts any text, including an empty one', () => {
    expect(privacyPolicySchema.safeParse({ privacyPolicy: '' }).success).toBe(
      true
    );
    expect(
      privacyPolicySchema.safeParse({ privacyPolicy: '# Polityka' }).success
    ).toBe(true);
  });

  it('rejects a missing field', () => {
    expect(privacyPolicySchema.safeParse({}).success).toBe(false);
  });
});

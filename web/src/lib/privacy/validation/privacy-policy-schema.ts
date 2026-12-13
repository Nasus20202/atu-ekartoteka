import { z } from 'zod';

/** The draft is saved as written; an empty text is how the policy is withdrawn. */
export const privacyPolicySchema = z.object({
  privacyPolicy: z.string(),
});

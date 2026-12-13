/** Every application setting as the server sends it (`settings` registry). */
export interface AppSettingsValues {
  tenantHistoryYearsBack: number;
  privacyPolicy: string | null;
}

/** The values `PATCH /api/admin/settings` answers with: only the keys sent. */
export type AppSettingsUpdate = Partial<AppSettingsValues>;

/** The public privacy policy as `GET /api/privacy` sends it. */
export interface PrivacyPolicyDto {
  privacyPolicy: string | null;
}

/**
 * Where the generated package list is served. It is a static file, not part of
 * the JavaScript bundle, so the licences page loads it when it renders and the
 * end-to-end tests can replace it with fixture data.
 */
export const THIRD_PARTY_PACKAGES_URL = '/licenses/third-party-packages.json';

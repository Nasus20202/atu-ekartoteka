const HOME_PATH = '/';
const UNSAFE_CHARACTERS = /[\\\u0000-\u001f]/;

/**
 * Whether a navigation target is a path of this application: exactly one
 * leading slash, no backslash (browsers read `/\host` as `//host`) and no
 * control character. Anything else could name another origin.
 */
export function isLocalPath(value: string): boolean {
  return (
    value.startsWith('/') &&
    !value.startsWith('//') &&
    !UNSAFE_CHARACTERS.test(value)
  );
}

/** The target itself when it is a path of this application, the home page otherwise. */
export function toLocalPath(value: string): string {
  return isLocalPath(value) ? value : HOME_PATH;
}

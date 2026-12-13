declare module '*.css';

// Allow importing CSS files as side effects
declare module '@/pages/globals.css' {
  const _default: unknown;
  export default _default;
}

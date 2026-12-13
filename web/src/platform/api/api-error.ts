export const HTTP_STATUS = {
  badRequest: 400,
  unauthorized: 401,
  forbidden: 403,
  notFound: 404,
} as const;

/** A read the server refused; the status tells the boundaries what to show. */
export class ApiError extends Error {
  readonly status: number;

  constructor(url: string, status: number) {
    super(`Request to ${url} failed with status ${status}`);
    this.name = 'ApiError';
    this.status = status;
  }
}

export function isApiNotFound(error: unknown): boolean {
  return error instanceof ApiError && error.status === HTTP_STATUS.notFound;
}

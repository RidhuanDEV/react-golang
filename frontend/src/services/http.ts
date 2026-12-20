import type { ApiSchemas } from '../types/api.js';

type ErrorBody = Partial<ApiSchemas['ErrorResponse']>;

/**
 * Extracts the API error message (string or validation list). For server
 * errors the request id is appended so a user report can be found in the logs.
 */
export async function readErrorMessage(res: Response, fallback: string): Promise<string> {
  const body: ErrorBody = await res.json().catch((): ErrorBody => ({}));
  const message: string = Array.isArray(body.message)
    ? body.message.join(', ')
    : body.message || fallback;
  return res.status >= 500 && body.requestId ? `${message} (ID: ${body.requestId})` : message;
}

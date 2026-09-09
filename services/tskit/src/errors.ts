export type ApiError = Readonly<{
  error: Readonly<{
    code: string;
    message: string;
    requestId: string;
    details?: readonly Readonly<{ path: string; message: string }>[];
  }>;
}>;

export function apiError(
  code: string,
  message: string,
  requestId: string,
  details?: ApiError["error"]["details"],
): ApiError {
  return details === undefined
    ? { error: { code, message, requestId } }
    : { error: { code, message, requestId, details } };
}

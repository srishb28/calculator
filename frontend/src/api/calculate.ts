export class ApiError extends Error {
  constructor(
    readonly code: string,
    message: string,
    readonly status?: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

interface ResponseBody {
  result?: unknown;
  error?: string;
  message?: string;
}

/**
 * Evaluates an expression on the backend.
 * @param expression The mathematical expression to evaluate.
 * @param signal An optional AbortSignal to cancel the request.
 * @returns A promise resolving to the calculated result.
 * @throws ApiError if the request fails or returns an error.
 * @throws AbortError if the request is aborted.
 */
export async function calculate(expression: string, signal?: AbortSignal): Promise<number> {
  let response: Response;
  try {
    response = await fetch("/api/v1/calculate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ expression }),
      signal,
    });
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new ApiError("network_error", "Could not reach the calculator service. Please try again.");
  }

  const body: ResponseBody | null = await response.json().catch(() => null);

  if (!response.ok) {
    throw new ApiError(
      body?.error ?? "unknown_error",
      body?.message ?? `Request failed (${response.status})`,
      response.status,
    );
  }
  if (typeof body?.result !== "number") {
    throw new ApiError("invalid_response", "Unexpected response from the calculator service.", response.status);
  }
  return body.result;
}

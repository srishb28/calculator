import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, calculate } from "./calculate";

function mockFetch(impl: () => Promise<Response>) {
  const fn = vi.fn(impl);
  vi.stubGlobal("fetch", fn);
  return fn;
}

const json = (body: unknown, status = 200) =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));

afterEach(() => vi.unstubAllGlobals());

describe("calculate", () => {
  it("posts the expression as JSON and returns the result", async () => {
    const fetchMock = mockFetch(() => json({ result: 14 }));

    await expect(calculate("2+3*4")).resolves.toBe(14);

    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe("/api/v1/calculate");
    expect(init.method).toBe("POST");
    expect(init.headers).toMatchObject({ "Content-Type": "application/json" });
    expect(JSON.parse(init.body as string)).toEqual({ expression: "2+3*4" });
  });

  it("throws an ApiError carrying the server's code and message", async () => {
    mockFetch(() => json({ error: "invalid_calculation", message: "division by zero" }, 422));

    await expect(calculate("1/0")).rejects.toMatchObject({
      name: "ApiError",
      code: "invalid_calculation",
      message: "division by zero",
      status: 422,
    });
  });

  it("falls back to a generic message when the error body is not JSON", async () => {
    mockFetch(() => Promise.resolve(new Response("<html>Bad Gateway</html>", { status: 502 })));

    await expect(calculate("1+1")).rejects.toMatchObject({
      code: "unknown_error",
      message: "Request failed (502)",
      status: 502,
    });
  });

  it("wraps network failures", async () => {
    mockFetch(() => Promise.reject(new TypeError("Failed to fetch")));

    const error = await calculate("1+1").catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ code: "network_error" });
  });

  it("lets AbortError through unchanged so callers can ignore cancelled requests", async () => {
    mockFetch(() => Promise.reject(new DOMException("aborted", "AbortError")));

    await expect(calculate("1+1")).rejects.toMatchObject({ name: "AbortError" });
  });

  it("rejects a success response without a numeric result", async () => {
    mockFetch(() => json({ result: "14" }));

    await expect(calculate("1+1")).rejects.toMatchObject({ code: "invalid_response" });
  });
});

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import App from "./App";

vi.mock("./api/calculate", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api/calculate")>()),
  calculate: vi.fn().mockRejectedValue(new Error("boom")),
}));

describe("App with an unexpected failure", () => {
  it("shows a generic message instead of leaking the error", async () => {
    render(<App />);

    for (const name of ["1", "add", "1", "calculate"]) {
      await userEvent.click(screen.getByRole("button", { name }));
    }

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(/something went wrong/i);
    expect(alert).not.toHaveTextContent("boom");
  });
});

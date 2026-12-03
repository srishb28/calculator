import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";

let fetchMock: ReturnType<typeof vi.fn>;

const reply = (body: unknown, status = 200) =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));

beforeEach(() => {
  fetchMock = vi.fn(() => reply({ result: 14 }));
  vi.stubGlobal("fetch", fetchMock);
});
afterEach(() => vi.unstubAllGlobals());

const display = () => screen.getByTestId("display");
const press = async (...names: string[]) => {
  for (const name of names) await userEvent.click(screen.getByRole("button", { name }));
};
const sentExpression = (call = 0) =>
  JSON.parse((fetchMock.mock.calls[call][1] as RequestInit).body as string).expression;
const resultOnce = (value: number) => fetchMock.mockImplementationOnce(() => reply({ result: value }));

describe("App", () => {
  it("shows 0 before anything is entered", () => {
    render(<App />);
    expect(display()).toHaveTextContent("0");
  });

  it("builds the expression in the display from keypad presses", async () => {
    render(<App />);

    await press("2", "add", "3", "multiply", "4");

    expect(display()).toHaveTextContent("2+3×4");
  });

  it("sends the expression in API syntax and shows the result with the expression above it", async () => {
    render(<App />);

    await press("2", "add", "3", "multiply", "4", "calculate");

    await waitFor(() => expect(display()).toHaveTextContent(/^14$/));
    expect(sentExpression()).toBe("2+3*4");
    expect(screen.getByText("2+3×4 =")).toBeInTheDocument();
  });

  it("supports brackets, square root, power and percent", async () => {
    render(<App />);

    await press("open bracket", "square root", "9", "close bracket", "power", "2", "percent", "close bracket");

    expect(display()).toHaveTextContent("(√(9)^2%)");
  });

  it("continues from the result when an operator is pressed, like a phone", async () => {
    resultOnce(4);
    resultOnce(8);
    render(<App />);

    await press("2", "add", "2", "calculate");
    await waitFor(() => expect(display()).toHaveTextContent(/^4$/));

    await press("add", "4");
    expect(display()).toHaveTextContent("4+4"); // the result was carried over

    await press("calculate");
    await waitFor(() => expect(display()).toHaveTextContent(/^8$/));
    expect(sentExpression(1)).toBe("4+4");
  });

  it("starts a new calculation when a digit is pressed after a result", async () => {
    render(<App />);
    await press("2", "add", "2", "calculate");
    await waitFor(() => expect(display()).toHaveTextContent(/^14$/));

    await press("5");

    expect(display()).toHaveTextContent(/^5$/);
    expect(screen.queryByText("2+2 =")).not.toBeInTheDocument(); // old expression line is gone
  });

  it("brackets a negative result when continuing from it", async () => {
    resultOnce(-2);
    render(<App />);
    await press("0", "subtract", "2", "calculate");
    await waitFor(() => expect(display()).toHaveTextContent(/^−2$/));

    await press("power");

    expect(display()).toHaveTextContent("(−2)^");
  });

  it("shows the value returned by the API without reformatting it", async () => {
    resultOnce(0.3);
    render(<App />);

    await press("1", "add", "2", "calculate");

    await waitFor(() => expect(display()).toHaveTextContent(/^0\.3$/));
  });

  it("does nothing when equals is pressed on a result", async () => {
    render(<App />);
    await press("1", "add", "1", "calculate");
    await waitFor(() => expect(display()).toHaveTextContent(/^14$/));

    await press("calculate");

    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("validates on the client without calling the API", async () => {
    render(<App />);

    await press("open bracket", "2", "calculate");

    expect(await screen.findByRole("alert")).toHaveTextContent(/opening bracket/i);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("asks for input when nothing has been entered", async () => {
    render(<App />);

    await press("calculate");

    expect(await screen.findByRole("alert")).toHaveTextContent(/enter an expression/i);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("shows the backend's error message and keeps the expression so it can be fixed", async () => {
    fetchMock.mockImplementationOnce(() => reply({ error: "invalid_calculation", message: "division by zero" }, 422));
    render(<App />);

    await press("1", "divide", "0", "calculate");

    expect(await screen.findByRole("alert")).toHaveTextContent("division by zero");
    expect(display()).toHaveTextContent("1÷0");
  });

  it("shows the backend's syntax error for an incomplete expression", async () => {
    fetchMock.mockImplementationOnce(() => reply({ error: "invalid_expression", message: "invalid expression" }, 400));
    render(<App />);

    await press("2", "multiply", "calculate");

    expect(await screen.findByRole("alert")).toHaveTextContent("invalid expression");
  });

  it("shows a friendly message when the service is unreachable", async () => {
    fetchMock.mockImplementationOnce(() => Promise.reject(new TypeError("Failed to fetch")));
    render(<App />);

    await press("1", "add", "1", "calculate");

    expect(await screen.findByRole("alert")).toHaveTextContent(/could not reach/i);
  });

  it("clears the error as soon as another key is pressed", async () => {
    render(<App />);
    await press("calculate");
    await screen.findByRole("alert");

    await press("1");

    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("disables the keys while a request is in flight", async () => {
    let resolve!: (r: Response) => void;
    fetchMock.mockImplementationOnce(() => new Promise<Response>((r) => (resolve = r)));
    render(<App />);

    await press("1", "add", "1", "calculate");
    expect(screen.getByRole("button", { name: "calculate" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "5" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "backspace" })).toBeDisabled();

    resolve(new Response(JSON.stringify({ result: 2 }), { status: 200 }));
    await waitFor(() => expect(screen.getByRole("button", { name: "calculate" })).toBeEnabled());
    expect(display()).toHaveTextContent(/^2$/);
  });

  it("backspace removes the last character", async () => {
    render(<App />);
    await press("1", "2", "add");

    await press("backspace");

    expect(display()).toHaveTextContent(/^12$/);
  });

  it("clear resets the display, the previous expression and any error", async () => {
    render(<App />);
    await press("2", "add", "3", "calculate");
    await waitFor(() => expect(display()).toHaveTextContent(/^14$/));

    await press("clear");

    expect(display()).toHaveTextContent(/^0$/);
    expect(screen.queryByText("2+3 =")).not.toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("clear cancels an in-flight request and re-enables the keys", async () => {
    fetchMock.mockImplementationOnce(
      (_url: string, init: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          init.signal?.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError")));
        }),
    );
    render(<App />);
    await press("1", "add", "1", "calculate");

    await press("clear");

    expect(screen.getByRole("button", { name: "calculate" })).toBeEnabled();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(display()).toHaveTextContent(/^0$/);
  });
});

import { useEffect, useRef, useState } from "react";
import { ApiError, calculate } from "./api/calculate";
import {
  ADVANCED_KEYS,
  EMPTY_ENTRY,
  MAIN_KEYS,
  backspace,
  press,
  prettify,
  type Entry,
  type Key,
} from "./lib/entry";
import { validateExpression } from "./lib/expression";

/**
 *  The main calculator application component.
 *  It manages the state of the calculator, handles user interactions, and communicates with the backend API.
 *  @returns The JSX element representing the calculator UI.
 */
export default function App() {
  const [entry, setEntry] = useState<Entry>(EMPTY_ENTRY);
  const [previous, setPrevious] = useState<string | null>(null); // last evaluated expression
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const inFlight = useRef<AbortController | null>(null);

  useEffect(() => () => inFlight.current?.abort(), []);

  const onKey = (key: Key) => {
    setError(null);
    setEntry(press(entry, key));
  };

  const onBackspace = () => {
    setError(null);
    setEntry(backspace(entry));
  };

  const onClear = () => {
    inFlight.current?.abort();
    setEntry(EMPTY_ENTRY);
    setPrevious(null);
    setError(null);
    setLoading(false);
  };

  const onEquals = async () => {
    if (entry.justEvaluated) return; // nothing new to calculate
    const problem = validateExpression(entry.expression);
    if (problem) {
      setError(problem);
      return;
    }

    inFlight.current?.abort();
    const controller = new AbortController();
    inFlight.current = controller;
    const sent = entry.expression;
    setLoading(true);
    setError(null);
    try {
      const value = await calculate(sent, controller.signal);
      setPrevious(sent);
      setEntry({ expression: String(value), justEvaluated: true });
    } catch (err) {
      if (controller.signal.aborted) return;
      setError(err instanceof ApiError ? err.message : "Something went wrong. Please try again.");
    } finally {
      if (inFlight.current === controller) setLoading(false);
    }
  };

  const keyButton = (key: Key) => (
    <button
      key={key.label}
      type="button"
      className={key.wide ? "key wide" : "key"}
      aria-label={key.name}
      disabled={loading}
      onClick={() => onKey(key)}
    >
      {key.label}
    </button>
  );

  return (
    <main className="calculator">
      <h1>Calculator</h1>

      <section className="display" aria-label="Display">
        <div className="previous">{entry.justEvaluated && previous ? `${prettify(previous)} =` : "\u00a0"}</div>
        <output data-testid="display" className="current" aria-live="polite">
          {prettify(entry.expression) || "0"}
        </output>
      </section>

      <div className="feedback">
        {error && (
          <p role="alert" className="error">
            {error}
          </p>
        )}
      </div>

      <div className="keypad">
        {ADVANCED_KEYS.map(keyButton)}
        <button type="button" className="key action" aria-label="clear" onClick={onClear}>
          C
        </button>
        <button type="button" className="key action" aria-label="backspace" disabled={loading} onClick={onBackspace}>
          ⌫
        </button>
        {MAIN_KEYS.map(keyButton)}
        <button type="button" className="key equals" aria-label="calculate" disabled={loading} onClick={onEquals}>
          {loading ? "…" : "="}
        </button>
      </div>
    </main>
  );
}

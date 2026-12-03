import { MAX_EXPRESSION_LENGTH } from "./expression";

/**
 * An entry in the calculator, consisting of an expression and a flag indicating whether it was just evaluated.
 * The expression is a string that can be sent to the backend for calculation.
 * The justEvaluated flag is true when the expression is a result that was just calculated. 
 */
export interface Entry {
  expression: string;
  /** True when `expression` is a result that was just calculated. */
  justEvaluated: boolean;
}

export interface Key {
  label: string;
  /** What is added to the expression (always the syntax the API accepts). */
  insert: string;
  /**
   * Indicates whether the key starts a new calculation or continues from the previous result.
   */
  kind: "start" | "continue";
  /** Accessible name when the label is a symbol. */
  name?: string;
  wide?: boolean;
}

/**
 * The keys available on the calculator, including advanced and main keys.
 * Each key has a label, an insert value, a kind indicating whether it starts or continues a calculation,
 * an optional accessible name, and an optional wide property for layout purposes.
 */
export const ADVANCED_KEYS: Key[] = [
  { label: "(", insert: "(", kind: "start", name: "open bracket" },
  { label: ")", insert: ")", kind: "continue", name: "close bracket" },
  { label: "√", insert: "sqrt(", kind: "start", name: "square root" },
  { label: "xʸ", insert: "^", kind: "continue", name: "power" },
];

/**
 * The main keys available on the calculator, including digits, operators, and special functions.
 * Each key has a label, an insert value, a kind indicating whether it starts or continues a calculation,
 * an optional accessible name, and an optional wide property for layout purposes.
 */
export const MAIN_KEYS: Key[] = [
  { label: "%", insert: "%", kind: "continue", name: "percent" },
  { label: "÷", insert: "/", kind: "continue", name: "divide" },
  { label: "7", insert: "7", kind: "start" },
  { label: "8", insert: "8", kind: "start" },
  { label: "9", insert: "9", kind: "start" },
  { label: "×", insert: "*", kind: "continue", name: "multiply" },
  { label: "4", insert: "4", kind: "start" },
  { label: "5", insert: "5", kind: "start" },
  { label: "6", insert: "6", kind: "start" },
  { label: "−", insert: "-", kind: "continue", name: "subtract" },
  { label: "1", insert: "1", kind: "start" },
  { label: "2", insert: "2", kind: "start" },
  { label: "3", insert: "3", kind: "start" },
  { label: "+", insert: "+", kind: "continue", name: "add" },
  { label: "0", insert: "0", kind: "start", wide: true },
  { label: ".", insert: ".", kind: "start", name: "decimal point" },
];

export const EMPTY_ENTRY: Entry = { expression: "", justEvaluated: false };

/** A negative result is bracketed when continued, so (-2) then ^2 is 4, not -4. */
function carry(result: string): string {
  return result.startsWith("-") ? `(${result})` : result;
}

const NON_PERCENT_SYMBOLS = new Set(["+", "-", "*", "/", "^", ".", "√"]);
/**
 * Handles a key press event in the calculator.
 * @param entry The current calculator entry.
 * @param key The key that was pressed.
 * @returns The updated calculator entry.
 */
export function press(entry: Entry, key: Key): Entry {
  let base = entry.expression;
  if (entry.justEvaluated) base = key.kind === "start" ? "" : carry(base);

  // One decimal point per number.
  if (key.insert === "." && /[\d.]*$/.exec(base)![0].includes(".")) return entry;

  // An operator with nothing before it works on zero.
  if (base === "" && /^[*/^%]$/.test(key.insert)) base = "0";

  // Allow at most one symbol in a row, except '%'.
  const lastChar = base.slice(-1);
  if (
    key.insert !== "%" &&
    NON_PERCENT_SYMBOLS.has(key.insert) &&
    NON_PERCENT_SYMBOLS.has(lastChar)
  ) {
    return entry;
  }
  
  const expression = base + key.insert;
  if (expression.length > MAX_EXPRESSION_LENGTH) return entry;
  return { expression, justEvaluated: false };
}

/**
 *    Handles a backspace event in the calculator.
 *    @param entry The current calculator entry.
 *    @returns The updated calculator entry after removing the last character or function.
 */
export function backspace(entry: Entry): Entry {
  const { expression } = entry;
  const cut = expression.endsWith("sqrt(") ? 5 : 1;
  return { expression: expression.slice(0, -cut), justEvaluated: false };
}

/** Display-only: shows × ÷ − √ instead of the ASCII the API receives. */
export function prettify(expression: string): string {
  return expression.replace(/\*/g, "×").replace(/\//g, "÷").replace(/-/g, "−").replace(/sqrt\(/g, "√(");
}

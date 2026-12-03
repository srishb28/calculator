import { describe, expect, it } from "vitest";
import { ADVANCED_KEYS, EMPTY_ENTRY, MAIN_KEYS, backspace, press, prettify, type Entry } from "./entry";
import { MAX_EXPRESSION_LENGTH } from "./expression";

const key = (label: string) => [...ADVANCED_KEYS, ...MAIN_KEYS].find((k) => k.label === label)!;
const typed = (...labels: string[]): Entry => labels.reduce((entry, label) => press(entry, key(label)), EMPTY_ENTRY);
const result = (expression: string): Entry => ({ expression, justEvaluated: true });

describe("press", () => {
  it("appends keys using the syntax the API accepts", () => {
    expect(typed("2", "+", "3", "×", "4").expression).toBe("2+3*4");
    expect(typed("(", "1", ")", "÷", "2").expression).toBe("(1)/2");
    expect(typed("√", "9", ")").expression).toBe("sqrt(9)");
    expect(typed("2", "xʸ", "3", "%").expression).toBe("2^3%");
  });

  describe("after a result", () => {
    it("continues from the result when an operator is pressed", () => {
      expect(press(result("4"), key("+"))).toEqual({ expression: "4+", justEvaluated: false });
      expect(press(result("4"), key("×")).expression).toBe("4*");
      expect(press(result("4"), key("xʸ")).expression).toBe("4^");
      expect(press(result("4"), key("%")).expression).toBe("4%");
    });

    it("starts a new calculation when a digit, point, bracket or sqrt is pressed", () => {
      expect(press(result("14"), key("5"))).toEqual({ expression: "5", justEvaluated: false });
      expect(press(result("14"), key(".")).expression).toBe(".");
      expect(press(result("14"), key("(")).expression).toBe("(");
      expect(press(result("14"), key("√")).expression).toBe("sqrt(");
    });

    it("brackets a negative result so the sign applies to the whole number", () => {
      expect(press(result("-2"), key("xʸ")).expression).toBe("(-2)^");
      expect(press(result("-2"), key("+")).expression).toBe("(-2)+");
    });
  });

  describe("decimal point", () => {
    it("allows only one per number", () => {
      const entry = typed("1", ".", "2");
      expect(press(entry, key("."))).toBe(entry);
    });

  });
  it("blocks ++ in a row", () => {
    const plusEntry = typed("5", "+");
    expect(press(plusEntry, key("+"))).toBe(plusEntry);
  });

  it("treats an operator with nothing before it as working on zero", () => {
    expect(typed("×").expression).toBe("0*");
    expect(typed("÷").expression).toBe("0/");
    expect(typed("xʸ").expression).toBe("0^");
    expect(typed("%").expression).toBe("0%");
  });

  it("allows a leading minus and plus as a sign", () => {
    expect(typed("−", "5").expression).toBe("-5");
    expect(typed("+", "5").expression).toBe("+5");
  });

  it("ignores keys that would exceed the length limit", () => {
    const full: Entry = { expression: "1".repeat(MAX_EXPRESSION_LENGTH), justEvaluated: false };
    expect(press(full, key("2"))).toBe(full);
    expect(press({ expression: "1".repeat(MAX_EXPRESSION_LENGTH - 1), justEvaluated: false }, key("2")).expression).toHaveLength(
      MAX_EXPRESSION_LENGTH,
    );
  });
});

describe("backspace", () => {
  it("removes the last character", () => {
    expect(backspace(typed("1", "2", "+"))).toEqual({ expression: "12", justEvaluated: false });
  });

  it("removes sqrt( as one unit", () => {
    expect(backspace(typed("2", "+", "√")).expression).toBe("2+");
  });

  it("is safe on an empty entry", () => {
    expect(backspace(EMPTY_ENTRY).expression).toBe("");
  });

  it("turns a result back into an editable entry", () => {
    expect(backspace(result("14"))).toEqual({ expression: "1", justEvaluated: false });
  });
});

describe("prettify", () => {
  it("shows display symbols without changing digits or brackets", () => {
    expect(prettify("2+3*4/5-1")).toBe("2+3×4÷5−1");
    expect(prettify("sqrt(9)")).toBe("√(9)");
  });
});

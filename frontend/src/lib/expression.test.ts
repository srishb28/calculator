import { describe, expect, it } from "vitest";
import { MAX_EXPRESSION_LENGTH, validateExpression } from "./expression";

describe("validateExpression", () => {
  it.each(["2+3*4", "(2+3)*4", "sqrt(16)+2^3", "20%*200", ".5+.5", "((1))", "2*"])("lets %j through", (input) => {
    // Grammar problems such as "2*" are the backend's job; only the basics are checked here.
    expect(validateExpression(input)).toBeNull();
  });

  it.each(["", "   "])("rejects empty input %j", (input) => {
    expect(validateExpression(input)).toMatch(/enter an expression/i);
  });

  it("rejects unbalanced brackets", () => {
    expect(validateExpression("(2+3")).toMatch(/opening bracket/i);
    expect(validateExpression("2+3)")).toMatch(/closing bracket/i);
    expect(validateExpression(")(")).toMatch(/closing bracket/i);
  });

  it("rejects expressions over the length limit", () => {
    expect(validateExpression("1".repeat(MAX_EXPRESSION_LENGTH))).toBeNull();
    expect(validateExpression("1".repeat(MAX_EXPRESSION_LENGTH + 1))).toMatch(/too long/i);
  });
});

export const MAX_EXPRESSION_LENGTH = 256; // keep in sync with calculator.MaxExpressionLength

/** Validates a mathematical expression for correctness.
 * @param expression The mathematical expression to validate.
 * @returns A string describing the problem if invalid, or null if valid.
 */
export function validateExpression(expression: string): string | null {
  if (expression.trim() === "") return "Enter an expression to calculate.";
  if (expression.length > MAX_EXPRESSION_LENGTH) {
    return `Expression is too long (maximum ${MAX_EXPRESSION_LENGTH} characters).`;
  }
  let depth = 0;
  for (const char of expression) {
    if (char === "(") depth++;
    if (char === ")" && --depth < 0) return "There is a closing bracket without a matching opening bracket.";
  }
  if (depth > 0) return "There is an opening bracket without a matching closing bracket.";
  return null;
}

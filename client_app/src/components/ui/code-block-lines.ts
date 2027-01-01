// Derives stable keys from the character range each rendered line occupies in
// the source text, so repeated lines still get unique keys.
export function splitCodeLines(code: string) {
  let offset = 0;
  return code
    .replace(/\n$/, "")
    .split("\n")
    .map((line) => {
      const lineKey = `${offset}:${line}`;
      offset += line.length + 1;
      return { lineKey, line };
    });
}

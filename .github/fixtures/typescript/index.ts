// Something for the oxlint step of _typescript.yml to lint.
export async function greet(name: Promise<string>): Promise<string> {
  return `Hello, ${await name}`;
}

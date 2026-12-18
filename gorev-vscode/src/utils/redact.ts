/** The names under which a secret is kept, as a field of an object */
const SECRET_NAME = /key|token|secret|password|authorization/i;

const MASK = '***';

/**
 * A copy of a value with every secret masked: whatever is kept under a name
 * that says it is one, at any depth. For what goes into a log
 */
export function redactSecrets<T>(value: T): T {
  if (Array.isArray(value)) {
    return value.map(redactSecrets) as unknown as T;
  }
  if (value === null || typeof value !== 'object') {
    return value;
  }

  // A value that serialises itself, a date for one, is masked in what it shows
  const shown = (value as unknown as { toJSON?: () => unknown }).toJSON?.();
  const source = shown === undefined ? value : shown;
  if (source === null || typeof source !== 'object') {
    return source as T;
  }

  return Object.fromEntries(
    Object.entries(source as Record<string, unknown>).map(([name, inner]) => [
      name,
      SECRET_NAME.test(name) ? MASK : redactSecrets(inner),
    ])
  ) as T;
}

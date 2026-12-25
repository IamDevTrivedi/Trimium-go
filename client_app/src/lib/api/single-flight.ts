const running = new Map<string, Promise<unknown>>();

export function singleFlight<T>(
  key: string,
  task: () => Promise<T>,
): Promise<T> {
  const current = running.get(key);
  if (current) return current as Promise<T>;

  const locks = typeof navigator === "undefined" ? undefined : navigator.locks;
  const promise = (locks ? locks.request(key, task) : task()).finally(() => {
    running.delete(key);
  }) as Promise<T>;
  running.set(key, promise);
  return promise;
}

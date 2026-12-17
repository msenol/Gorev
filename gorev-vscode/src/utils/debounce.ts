/**
 * Debouncing utility for controlling function execution frequency
 * Prevents rapid successive calls to expensive operations
 */

export interface DebounceOptions {
  delay?: number;
  immediate?: boolean;
  maxWait?: number;
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export interface DebouncedFunction<T extends (...args: any[]) => any> {
  (...args: Parameters<T>): Promise<ReturnType<T>>;
  cancel(): void;
  flush(): Promise<ReturnType<T> | undefined>;
  pending(): boolean;
}

/** The promise of a call that has not run yet, and how to settle it */
interface PendingCall<T> {
  promise: Promise<T>;
  resolve: (value: T) => void;
  reject: (reason: unknown) => void;
}

/**
 * Creates a debounced version of the provided function
 * @param func Function to debounce
 * @param options Debounce configuration
 */
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export function debounce<T extends (...args: any[]) => any>(
  func: T,
  options: DebounceOptions = {}
): DebouncedFunction<T> {
  const { delay = 500, immediate = false, maxWait } = options;

  let timeoutId: NodeJS.Timeout | undefined;
  let maxTimeoutId: NodeJS.Timeout | undefined;
  let lastCallTime: number | undefined;
  let lastInvokeTime: number | undefined;
  let lastArgs: Parameters<T> | undefined;
  let result: ReturnType<T> | undefined;
  let isInvoking = false;

  // The call waiting for the trailing edge, and the promise it will settle
  let waiting: PendingCall<ReturnType<T>> | undefined;

  function shouldInvoke(time: number): boolean {
    if (lastCallTime === undefined) return true;
    if (time - lastCallTime >= delay) return true;
    // maxWait counts from the last invocation, so a steady stream of calls
    // cannot postpone the trailing edge forever
    if (maxWait !== undefined && lastInvokeTime !== undefined && time - lastInvokeTime >= maxWait) {
      return true;
    }
    return false;
  }

  /** Settles the call that is waiting, if any, and forgets it */
  function settleWaiting(settle: (call: PendingCall<ReturnType<T>>) => void): void {
    if (waiting) {
      settle(waiting);
    }
    waiting = undefined;
  }

  function invokeFunc(): ReturnType<T> {
    const args = lastArgs || ([] as unknown as Parameters<T>);
    lastArgs = undefined;
    lastInvokeTime = Date.now();
    isInvoking = true;

    try {
      result = func.apply(null, args) as ReturnType<T>;
      isInvoking = false;
      return result as ReturnType<T>;
    } catch (error) {
      isInvoking = false;
      throw error;
    }
  }

  /** Starts a cycle: the leading edge of a call that runs now */
  function startCycle(): void {
    lastCallTime = Date.now();
    lastInvokeTime = lastCallTime;

    if (maxWait !== undefined) {
      maxTimeoutId = setTimeout(timerExpired, maxWait);
    }
  }

  function timerExpired(): void {
    const time = Date.now();
    if (shouldInvoke(time)) {
      trailingEdge();
    } else {
      timeoutId = setTimeout(timerExpired, delay - (time - (lastCallTime || 0)));
    }
  }

  function trailingEdge(): void {
    timeoutId = undefined;

    if (lastArgs) {
      try {
        settleWaiting((call) => call.resolve(invokeFunc()));
      } catch (error) {
        settleWaiting((call) => call.reject(error));
      }
    }

    lastCallTime = undefined;
    if (maxTimeoutId) {
      clearTimeout(maxTimeoutId);
      maxTimeoutId = undefined;
    }
  }

  function cancel(): void {
    if (timeoutId) {
      clearTimeout(timeoutId);
      timeoutId = undefined;
    }
    if (maxTimeoutId) {
      clearTimeout(maxTimeoutId);
      maxTimeoutId = undefined;
    }

    settleWaiting((call) => call.reject(new Error('Debounced function cancelled')));

    lastCallTime = undefined;
    lastArgs = undefined;
    isInvoking = false;
  }

  async function flush(): Promise<ReturnType<T> | undefined> {
    if (timeoutId) {
      clearTimeout(timeoutId);
      timeoutId = undefined;

      if (lastArgs) {
        try {
          const result = invokeFunc();
          settleWaiting((call) => call.resolve(result));
          return result;
        } catch (error) {
          settleWaiting((call) => call.reject(error));
          throw error;
        }
      }
    }
    return result;
  }

  function pending(): boolean {
    return timeoutId !== undefined || isInvoking;
  }

  function debounced(...args: Parameters<T>): Promise<ReturnType<T>> {
    const time = Date.now();
    const isInvokeNow = shouldInvoke(time);

    lastArgs = args;
    lastCallTime = time;

    // Calls during the wait share the promise of the call that is waiting
    if (waiting && !isInvokeNow) {
      return waiting.promise;
    }

    // The promise of this call, settled once the function has run for it
    let resolve!: (value: ReturnType<T>) => void;
    let reject!: (reason: unknown) => void;
    const promise = new Promise<ReturnType<T>>((res, rej) => {
      resolve = res;
      reject = rej;
    });
    waiting = { promise, resolve, reject };

    if (isInvokeNow) {
      if (timeoutId === undefined) {
        startCycle();
        if (immediate) {
          // The call has run: settle with its result, which is undefined
          // for a function that returns nothing
          try {
            settleWaiting((call) => call.resolve(invokeFunc()));
          } catch (error) {
            settleWaiting((call) => call.reject(error));
          }
        } else {
          // For non-immediate mode, we need to wait for trailing edge
          timeoutId = setTimeout(timerExpired, delay);
        }
      }
    } else {
      timeoutId = setTimeout(timerExpired, delay);
    }

    return promise;
  }

  debounced.cancel = cancel;
  debounced.flush = flush;
  debounced.pending = pending;

  return debounced;
}

/**
 * Specialized debounce for refresh operations
 * Optimized for tree view refreshes with sensible defaults
 */
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export function debounceRefresh<T extends (...args: any[]) => any>(
  func: T,
  delay = 500
): DebouncedFunction<T> {
  return debounce(func, {
    delay,
    immediate: false,
    maxWait: delay * 3, // Ensure execution within 3x delay at most
  });
}

/**
 * Specialized debounce for configuration changes
 * Uses immediate execution to provide responsive UI feedback
 */
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export function debounceConfig<T extends (...args: any[]) => any>(
  func: T,
  delay = 100
): DebouncedFunction<T> {
  return debounce(func, {
    delay,
    immediate: true,
    maxWait: delay * 2,
  });
}

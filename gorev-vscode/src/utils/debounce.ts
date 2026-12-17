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

  // Promise tracking for async support
  let resolvePromise: ((value: ReturnType<T>) => void) | undefined;
  let rejectPromise: ((reason: unknown) => void) | undefined;
  let activePromise: Promise<ReturnType<T>> | undefined;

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

  function resolvePending(value: ReturnType<T>): void {
    if (resolvePromise) {
      resolvePromise(value);
    }
    resolvePromise = undefined;
    rejectPromise = undefined;
    activePromise = undefined;
  }

  function rejectPending(reason: unknown): void {
    if (rejectPromise) {
      rejectPromise(reason);
    }
    resolvePromise = undefined;
    rejectPromise = undefined;
    activePromise = undefined;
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

  function leadingEdge(): ReturnType<T> | undefined {
    lastCallTime = Date.now();
    lastInvokeTime = lastCallTime;

    if (maxWait !== undefined) {
      maxTimeoutId = setTimeout(timerExpired, maxWait);
    }

    return immediate ? invokeFunc() : result;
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
        resolvePending(invokeFunc());
      } catch (error) {
        rejectPending(error);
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

    rejectPending(new Error('Debounced function cancelled'));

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
          const invokeResult = invokeFunc();
          resolvePending(invokeResult);
          return invokeResult;
        } catch (error) {
          rejectPending(error);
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

    // Return existing promise if one is active
    if (activePromise && !isInvokeNow) {
      return activePromise;
    }

    // Create new promise for this invocation
    const promise = new Promise<ReturnType<T>>((resolve, reject) => {
      resolvePromise = resolve;
      rejectPromise = reject;
    });
    activePromise = promise;

    if (isInvokeNow) {
      if (timeoutId === undefined) {
        try {
          const invokeResult = leadingEdge();
          if (!immediate && resolvePromise) {
            // For non-immediate mode, we need to wait for trailing edge
            timeoutId = setTimeout(timerExpired, delay);
          } else if (immediate && resolvePromise) {
            // Immediate mode: the call has run, resolve with its result
            // (undefined for a function that returns nothing)
            resolvePending(invokeResult as ReturnType<T>);
          }
        } catch (error) {
          rejectPending(error);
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

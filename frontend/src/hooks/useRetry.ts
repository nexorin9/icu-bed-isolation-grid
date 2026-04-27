import { useState, useCallback, useRef, useEffect } from 'react';

/**
 * 重试配置
 */
interface RetryConfig {
  maxRetries: number;
  initialDelay: number;
  maxDelay: number;
  backoffFactor: number;
}

const DEFAULT_RETRY_CONFIG: RetryConfig = {
  maxRetries: 3,
  initialDelay: 1000,
  maxDelay: 10000,
  backoffFactor: 2,
};

/**
 * 重试状态
 */
interface RetryState {
  isRetrying: boolean;
  retryCount: number;
  error: Error | null;
  nextRetryIn: number;
}

/**
 * useRetry Hook
 * 提供网络请求重试功能
 */
export function useRetry<T>(
  asyncFn: () => Promise<T>,
  config: Partial<RetryConfig> = {}
) {
  const retryConfig = { ...DEFAULT_RETRY_CONFIG, ...config };
  const [state, setState] = useState<RetryState>({
    isRetrying: false,
    retryCount: 0,
    error: null,
    nextRetryIn: 0,
  });

  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const abortControllerRef = useRef<AbortController | null>(null);

  // 清理定时器
  useEffect(() => {
    return () => {
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current);
      }
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, []);

  // 计算下次重试延迟
  const calculateDelay = useCallback((retryCount: number): number => {
    const delay = retryConfig.initialDelay * Math.pow(retryConfig.backoffFactor, retryCount);
    return Math.min(delay, retryConfig.maxDelay);
  }, [retryConfig]);

  // 执行请求
  const execute = useCallback(async (): Promise<T | null> => {
    // 取消之前的请求
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }
    abortControllerRef.current = new AbortController();

    try {
      const result = await asyncFn();
      setState({
        isRetrying: false,
        retryCount: 0,
        error: null,
        nextRetryIn: 0,
      });
      return result;
    } catch (err) {
      const error = err instanceof Error ? err : new Error(String(err));
      setState((prev) => ({
        ...prev,
        error,
        isRetrying: false,
      }));
      return null;
    }
  }, [asyncFn]);

  // 重试
  const retry = useCallback(async (): Promise<T | null> => {
    setState((prev) => {
      if (prev.retryCount >= retryConfig.maxRetries) {
        return prev;
      }
      return {
        ...prev,
        isRetrying: true,
        retryCount: prev.retryCount + 1,
      };
    });

    return execute();
  }, [execute, retryConfig.maxRetries]);

  // 自动重试（带退避）
  const retryWithBackoff = useCallback(async (): Promise<T | null> => {
    const currentCount = state.retryCount;

    if (currentCount >= retryConfig.maxRetries) {
      setState((prev) => ({
        ...prev,
        isRetrying: false,
      }));
      return null;
    }

    const delay = calculateDelay(currentCount);

    setState((prev) => ({
      ...prev,
      isRetrying: true,
      nextRetryIn: delay,
    }));

    return new Promise((resolve) => {
      timeoutRef.current = setTimeout(async () => {
        const result = await retry();
        resolve(result);
      }, delay);
    });
  }, [state.retryCount, retryConfig.maxRetries, calculateDelay, retry]);

  // 重置状态
  const reset = useCallback(() => {
    if (timeoutRef.current) {
      clearTimeout(timeoutRef.current);
    }
    setState({
      isRetrying: false,
      retryCount: 0,
      error: null,
      nextRetryIn: 0,
    });
  }, []);

  // 取消重试
  const cancel = useCallback(() => {
    if (timeoutRef.current) {
      clearTimeout(timeoutRef.current);
    }
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }
    setState((prev) => ({
      ...prev,
      isRetrying: false,
      nextRetryIn: 0,
    }));
  }, []);

  return {
    ...state,
    execute,
    retry,
    retryWithBackoff,
    reset,
    cancel,
    canRetry: state.retryCount < retryConfig.maxRetries,
  };
}

/**
 * 网络错误类型
 */
export type NetworkErrorType = {
  message: string;
  statusCode?: number;
  responseData?: unknown;
};

export class NetworkError extends Error {
  statusCode?: number;
  responseData?: unknown;

  constructor(
    message: string,
    statusCode?: number,
    responseData?: unknown
  ) {
    super(message);
    this.name = 'NetworkError';
    this.statusCode = statusCode;
    this.responseData = responseData;
  }
}

/**
 * 判断是否为网络错误
 */
export function isNetworkError(error: unknown): error is NetworkError {
  return error instanceof NetworkError;
}

/**
 * 判断是否可重试的错误
 */
export function isRetryableError(error: unknown): boolean {
  if (error instanceof NetworkError) {
    // 5xx 服务器错误可重试
    if (error.statusCode && error.statusCode >= 500) {
      return true;
    }
    // 429 请求过多可重试
    if (error.statusCode === 429) {
      return true;
    }
    // 网络连接错误可重试
    if (!error.statusCode) {
      return true;
    }
  }
  // 超时错误可重试
  if (error instanceof Error) {
    const message = error.message.toLowerCase();
    if (
      message.includes('timeout') ||
      message.includes('network') ||
      message.includes('econnrefused') ||
      message.includes('enotfound')
    ) {
      return true;
    }
  }
  return false;
}

/**
 * 带重试的 fetch 封装
 */
export async function fetchWithRetry<T>(
  url: string,
  options: RequestInit = {},
  retryConfig: Partial<RetryConfig> = {}
): Promise<T> {
  const config = { ...DEFAULT_RETRY_CONFIG, ...retryConfig };
  let lastError: Error | null = null;

  for (let attempt = 0; attempt <= config.maxRetries; attempt++) {
    try {
      const response = await fetch(url, options);

      if (!response.ok) {
        const responseData = await response.json().catch(() => null);
        throw new NetworkError(
          `HTTP ${response.status}: ${response.statusText}`,
          response.status,
          responseData
        );
      }

      return await response.json();
    } catch (error) {
      lastError = error instanceof Error ? error : new Error(String(error));

      // 如果不是可重试的错误，直接抛出
      if (!isRetryableError(error)) {
        throw error;
      }

      // 如果还有重试机会，等待后重试
      if (attempt < config.maxRetries) {
        const delay = config.initialDelay * Math.pow(config.backoffFactor, attempt);
        await new Promise((resolve) => setTimeout(resolve, delay));
      }
    }
  }

  throw lastError || new Error('请求失败');
}

export default useRetry;

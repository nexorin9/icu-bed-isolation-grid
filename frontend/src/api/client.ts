import axios, { type AxiosError, type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

/**
 * API 错误类型
 */
export type ApiErrorType = {
  message: string;
  statusCode: number;
  code?: string;
  details?: string;
  requestId?: string;
};

export class ApiError extends Error {
  statusCode: number;
  code?: string;
  details?: string;
  requestId?: string;

  constructor(
    message: string,
    statusCode: number,
    code?: string,
    details?: string,
    requestId?: string
  ) {
    super(message);
    this.name = 'ApiError';
    this.statusCode = statusCode;
    this.code = code;
    this.details = details;
    this.requestId = requestId;
  }
}

/**
 * 创建 API 客户端
 */
export const apiClient: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 10000,
});

/**
 * 请求拦截器：添加请求 ID
 */
apiClient.interceptors.request.use(
  (config) => {
    // 添加请求 ID
    const requestId = `req_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
    config.headers['X-Request-ID'] = requestId;

    // 记录请求日志（开发环境）
    if (import.meta.env.DEV) {
      console.log(`[API Request] ${config.method?.toUpperCase()} ${config.url}`, {
        requestId,
        params: config.params,
        data: config.data,
      });
    }

    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

/**
 * 响应拦截器：统一错误处理
 */
apiClient.interceptors.response.use(
  (response: AxiosResponse) => {
    // 记录响应日志（开发环境）
    if (import.meta.env.DEV) {
      console.log(`[API Response] ${response.config.method?.toUpperCase()} ${response.config.url}`, {
        status: response.status,
        data: response.data,
      });
    }

    // 检查业务逻辑错误
    if (response.data && response.data.success === false) {
      throw new ApiError(
        response.data.error || response.data.message || '请求失败',
        response.status,
        response.data.code,
        response.data.details,
        response.data.requestId
      );
    }

    return response;
  },
  (error: AxiosError) => {
    // 处理网络错误
    if (!error.response) {
      // 网络连接错误
      const networkError = new ApiError(
        '网络连接失败，请检查网络设置',
        0,
        'NETWORK_ERROR',
        error.message
      );
      console.error('[API Network Error]', error.message);
      return Promise.reject(networkError);
    }

    // 处理 HTTP 错误
    const { response } = error;
    const errorData = response.data as {
      error?: string;
      message?: string;
      code?: string;
      details?: string;
      requestId?: string;
    };

    const apiError = new ApiError(
      errorData?.error || errorData?.message || `HTTP ${response.status}: ${response.statusText}`,
      response.status,
      errorData?.code,
      errorData?.details,
      errorData?.requestId
    );

    // 记录错误日志
    console.error('[API Error]', {
      url: error.config?.url,
      method: error.config?.method,
      status: response.status,
      error: apiError.message,
      code: apiError.code,
      requestId: apiError.requestId,
    });

    return Promise.reject(apiError);
  }
);

/**
 * 带重试的请求函数
 */
export async function requestWithRetry<T>(
  config: AxiosRequestConfig,
  maxRetries: number = 3,
  delay: number = 1000
): Promise<T> {
  let lastError: Error | null = null;

  for (let attempt = 0; attempt <= maxRetries; attempt++) {
    try {
      const response = await apiClient.request<T>(config);
      return response.data;
    } catch (error) {
      lastError = error instanceof Error ? error : new Error(String(error));

      // 判断是否可重试
      if (error instanceof ApiError) {
        // 4xx 客户端错误不重试（除了 429）
        if (error.statusCode >= 400 && error.statusCode < 500 && error.statusCode !== 429) {
          throw error;
        }
      }

      // 如果还有重试机会，等待后重试
      if (attempt < maxRetries) {
        const retryDelay = delay * Math.pow(2, attempt); // 指数退避
        console.log(`[API Retry] Attempt ${attempt + 1}/${maxRetries}, waiting ${retryDelay}ms...`);
        await new Promise((resolve) => setTimeout(resolve, retryDelay));
      }
    }
  }

  throw lastError || new Error('请求失败');
}

/**
 * 检查网络连接状态
 */
export function checkNetworkStatus(): Promise<boolean> {
  return apiClient
    .get('/../health')
    .then(() => true)
    .catch(() => false);
}

export default apiClient;

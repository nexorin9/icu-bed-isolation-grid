import { describe, it, expect, vi, beforeEach } from 'vitest';
import axios from 'axios';

// Mock axios at top level
const mockAxiosInstance = {
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  delete: vi.fn(),
  interceptors: {
    request: {
      use: vi.fn(),
    },
    response: {
      use: vi.fn(),
    },
  },
};

vi.mock('axios', () => ({
  default: {
    create: vi.fn(() => mockAxiosInstance),
  },
}));

describe('API Client', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should create axios instance with correct config', async () => {
    // Re-import to trigger the module
    vi.resetModules();
    await import('./client');

    expect(axios.create).toHaveBeenCalledWith({
      baseURL: expect.stringContaining('/api'),
      headers: {
        'Content-Type': 'application/json',
      },
      timeout: 10000,
    });
  });

  it('should have response interceptor', async () => {
    vi.resetModules();
    await import('./client');

    expect(mockAxiosInstance.interceptors.response.use).toHaveBeenCalled();
  });

  it('should export apiClient with HTTP methods', async () => {
    vi.resetModules();
    const { default: apiClient } = await import('./client');

    expect(apiClient).toBeDefined();
    expect(apiClient.get).toBeDefined();
    expect(apiClient.post).toBeDefined();
    expect(apiClient.put).toBeDefined();
    expect(apiClient.delete).toBeDefined();
  });
});

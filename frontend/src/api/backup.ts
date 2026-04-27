import apiClient from './client';

// 备份信息类型
export interface BackupInfo {
  id: string;
  filename: string;
  created_at: string;
  size: number;
  description: string;
}

// 备份统计类型
export interface BackupStatistics {
  total_backups: number;
  total_size: number;
  backup_dir: string;
}

// 创建备份请求
export interface CreateBackupRequest {
  description?: string;
}

// 恢复备份请求
export interface RestoreBackupRequest {
  backupId: string;
}

// 备份 API
export const backupApi = {
  // 获取所有备份列表
  getAll: async (): Promise<BackupInfo[]> => {
    const response = await apiClient.get('/backup');
    return response.data.data || [];
  },

  // 获取备份统计信息
  getStatistics: async (): Promise<BackupStatistics> => {
    const response = await apiClient.get('/backup/statistics');
    return response.data.data;
  },

  // 创建备份
  create: async (description?: string): Promise<BackupInfo> => {
    const response = await apiClient.post('/backup', { description });
    return response.data.data;
  },

  // 获取单个备份信息
  getById: async (id: string): Promise<BackupInfo> => {
    const response = await apiClient.get(`/backup/${id}`);
    return response.data.data;
  },

  // 下载备份文件
  download: async (id: string): Promise<Blob> => {
    const response = await apiClient.get(`/backup/${id}/download`, {
      responseType: 'blob',
    });
    return response.data;
  },

  // 删除备份
  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/backup/${id}`);
  },

  // 恢复备份
  restore: async (backupId: string): Promise<void> => {
    await apiClient.post('/restore', { backupId });
  },
};

export default backupApi;

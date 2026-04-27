import React, { useState, useCallback, useEffect } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  Button,
  List,
  ListItem,
  ListItemText,
  ListItemSecondaryAction,
  IconButton,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Chip,
  Alert,
  CircularProgress,
  Tooltip,
  Divider,
} from '@mui/material';
import {
  Backup as BackupIcon,
  Restore as RestoreIcon,
  Delete as DeleteIcon,
  Download as DownloadIcon,
  Refresh as RefreshIcon,
  Add as AddIcon,
} from '@mui/icons-material';
import backupApi, { type BackupInfo, type BackupStatistics } from '../api/backup';

// 格式化文件大小
const formatSize = (bytes: number): string => {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
};

// 格式化日期时间
const formatDateTime = (dateStr: string): string => {
  try {
    const date = new Date(dateStr);
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch {
    return dateStr;
  }
};

const BackupPanel: React.FC = () => {
  const [backups, setBackups] = useState<BackupInfo[]>([]);
  const [statistics, setStatistics] = useState<BackupStatistics | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  // 对话框状态
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [restoreDialogOpen, setRestoreDialogOpen] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [selectedBackup, setSelectedBackup] = useState<BackupInfo | null>(null);
  const [backupDescription, setBackupDescription] = useState('');
  const [actionLoading, setActionLoading] = useState(false);

  // 加载备份列表
  const loadBackups = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [backupsData, statsData] = await Promise.all([
        backupApi.getAll(),
        backupApi.getStatistics(),
      ]);
      setBackups(backupsData);
      setStatistics(statsData);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载备份列表失败');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      loadBackups();
    }, 0);
    return () => clearTimeout(timer);
  }, [loadBackups]);

  // 创建备份
  const handleCreateBackup = async () => {
    setActionLoading(true);
    setError(null);
    try {
      await backupApi.create(backupDescription || '手动备份');
      setSuccess('备份创建成功');
      setCreateDialogOpen(false);
      setBackupDescription('');
      loadBackups();
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建备份失败');
    } finally {
      setActionLoading(false);
    }
  };

  // 恢复备份
  const handleRestoreBackup = async () => {
    if (!selectedBackup) return;
    setActionLoading(true);
    setError(null);
    try {
      await backupApi.restore(selectedBackup.id);
      setSuccess('恢复成功');
      setRestoreDialogOpen(false);
      setSelectedBackup(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : '恢复备份失败');
    } finally {
      setActionLoading(false);
    }
  };

  // 删除备份
  const handleDeleteBackup = async () => {
    if (!selectedBackup) return;
    setActionLoading(true);
    setError(null);
    try {
      await backupApi.delete(selectedBackup.id);
      setSuccess('删除成功');
      setDeleteDialogOpen(false);
      setSelectedBackup(null);
      loadBackups();
    } catch (err) {
      setError(err instanceof Error ? err.message : '删除备份失败');
    } finally {
      setActionLoading(false);
    }
  };

  // 下载备份
  const handleDownloadBackup = async (backup: BackupInfo) => {
    try {
      const blob = await backupApi.download(backup.id);
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = backup.filename;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    } catch (err) {
      setError(err instanceof Error ? err.message : '下载备份失败');
    }
  };

  // 清除提示
  useEffect(() => {
    if (success) {
      const timer = setTimeout(() => setSuccess(null), 3000);
      return () => clearTimeout(timer);
    }
  }, [success]);

  useEffect(() => {
    if (error) {
      const timer = setTimeout(() => setError(null), 5000);
      return () => clearTimeout(timer);
    }
  }, [error]);

  return (
    <Box>
      {/* 错误/成功提示 */}
      {error && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError(null)}>
          {error}
        </Alert>
      )}
      {success && (
        <Alert severity="success" sx={{ mb: 2 }} onClose={() => setSuccess(null)}>
          {success}
        </Alert>
      )}

      {/* 统计卡片 */}
      {statistics && (
        <Card sx={{ mb: 2 }}>
          <CardContent>
            <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 3 }}>
                <Box>
                  <Typography variant="h4" component="div">
                    {statistics.total_backups}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    备份总数
                  </Typography>
                </Box>
                <Divider orientation="vertical" flexItem />
                <Box>
                  <Typography variant="h4" component="div">
                    {formatSize(statistics.total_size)}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    总大小
                  </Typography>
                </Box>
              </Box>
              <Box sx={{ display: 'flex', gap: 1 }}>
                <Button
                  variant="outlined"
                  startIcon={<RefreshIcon />}
                  onClick={loadBackups}
                  disabled={loading}
                >
                  刷新
                </Button>
                <Button
                  variant="contained"
                  startIcon={<AddIcon />}
                  onClick={() => setCreateDialogOpen(true)}
                >
                  创建备份
                </Button>
              </Box>
            </Box>
          </CardContent>
        </Card>
      )}

      {/* 备份列表 */}
      <Card>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            备份列表
          </Typography>

          {loading ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', p: 3 }}>
              <CircularProgress />
            </Box>
          ) : backups.length === 0 ? (
            <Box sx={{ textAlign: 'center', py: 4, color: 'text.secondary' }}>
              <BackupIcon sx={{ fontSize: 48, opacity: 0.5, mb: 1 }} />
              <Typography>暂无备份</Typography>
              <Typography variant="body2">点击上方"创建备份"按钮创建第一个备份</Typography>
            </Box>
          ) : (
            <List>
              {backups.map((backup, index) => (
                <React.Fragment key={backup.id}>
                  {index > 0 && <Divider />}
                  <ListItem>
                    <ListItemText
                      primary={
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                          <Typography variant="subtitle1">{backup.filename}</Typography>
                          <Chip
                            label={formatSize(backup.size)}
                            size="small"
                            variant="outlined"
                          />
                        </Box>
                      }
                      secondary={
                        <Box>
                          <Typography variant="body2" color="text.secondary">
                            创建时间: {formatDateTime(backup.created_at)}
                          </Typography>
                          {backup.description && (
                            <Typography variant="body2" color="text.secondary">
                              描述: {backup.description}
                            </Typography>
                          )}
                        </Box>
                      }
                    />
                    <ListItemSecondaryAction>
                      <Tooltip title="下载">
                        <IconButton
                          edge="end"
                          onClick={() => handleDownloadBackup(backup)}
                          sx={{ mr: 0.5 }}
                        >
                          <DownloadIcon />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title="恢复">
                        <IconButton
                          edge="end"
                          onClick={() => {
                            setSelectedBackup(backup);
                            setRestoreDialogOpen(true);
                          }}
                          sx={{ mr: 0.5 }}
                          color="primary"
                        >
                          <RestoreIcon />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title="删除">
                        <IconButton
                          edge="end"
                          onClick={() => {
                            setSelectedBackup(backup);
                            setDeleteDialogOpen(true);
                          }}
                          color="error"
                        >
                          <DeleteIcon />
                        </IconButton>
                      </Tooltip>
                    </ListItemSecondaryAction>
                  </ListItem>
                </React.Fragment>
              ))}
            </List>
          )}
        </CardContent>
      </Card>

      {/* 创建备份对话框 */}
      <Dialog open={createDialogOpen} onClose={() => setCreateDialogOpen(false)}>
        <DialogTitle>创建备份</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            margin="dense"
            label="备份描述（可选）"
            fullWidth
            variant="outlined"
            value={backupDescription}
            onChange={(e) => setBackupDescription(e.target.value)}
            placeholder="例如：每日备份、升级前备份"
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCreateDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleCreateBackup}
            variant="contained"
            disabled={actionLoading}
            startIcon={actionLoading ? <CircularProgress size={20} /> : <BackupIcon />}
          >
            创建
          </Button>
        </DialogActions>
      </Dialog>

      {/* 恢复备份对话框 */}
      <Dialog open={restoreDialogOpen} onClose={() => setRestoreDialogOpen(false)}>
        <DialogTitle>恢复备份</DialogTitle>
        <DialogContent>
          <Alert severity="warning" sx={{ mb: 2 }}>
            恢复备份将覆盖当前所有数据（床位、患者、规则），此操作不可撤销！
          </Alert>
          {selectedBackup && (
            <Box>
              <Typography variant="body2" color="text.secondary">
                备份文件: {selectedBackup.filename}
              </Typography>
              <Typography variant="body2" color="text.secondary">
                创建时间: {formatDateTime(selectedBackup.created_at)}
              </Typography>
              {selectedBackup.description && (
                <Typography variant="body2" color="text.secondary">
                  描述: {selectedBackup.description}
                </Typography>
              )}
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRestoreDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleRestoreBackup}
            variant="contained"
            color="warning"
            disabled={actionLoading}
            startIcon={actionLoading ? <CircularProgress size={20} /> : <RestoreIcon />}
          >
            确认恢复
          </Button>
        </DialogActions>
      </Dialog>

      {/* 删除备份对话框 */}
      <Dialog open={deleteDialogOpen} onClose={() => setDeleteDialogOpen(false)}>
        <DialogTitle>删除备份</DialogTitle>
        <DialogContent>
          <Alert severity="error" sx={{ mb: 2 }}>
            确定要删除此备份吗？此操作不可撤销！
          </Alert>
          {selectedBackup && (
            <Box>
              <Typography variant="body2" color="text.secondary">
                备份文件: {selectedBackup.filename}
              </Typography>
              <Typography variant="body2" color="text.secondary">
                创建时间: {formatDateTime(selectedBackup.created_at)}
              </Typography>
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleDeleteBackup}
            variant="contained"
            color="error"
            disabled={actionLoading}
            startIcon={actionLoading ? <CircularProgress size={20} /> : <DeleteIcon />}
          >
            确认删除
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
};

export default BackupPanel;

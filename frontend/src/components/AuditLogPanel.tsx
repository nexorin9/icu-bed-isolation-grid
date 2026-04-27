import React, { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  Chip,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TablePagination,
  IconButton,
  Tooltip,
  MenuItem,
  Select,
  FormControl,
  InputLabel,
  Button,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Paper,
  Skeleton,
  Alert,
} from '@mui/material';
import {
  Refresh as RefreshIcon,
  Delete as DeleteIcon,
  Info as InfoIcon,
  Person as PersonIcon,
  Hotel as BedIcon,
  Rule as RuleIcon,
} from '@mui/icons-material';
import {
  auditLogsApi,
  actionLabels,
  actionColors,
} from '../api';
import type {
  AuditLog,
  AuditAction,
  AuditLogStatistics,
} from '../api';

const AuditLogPanel: React.FC = () => {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [statistics, setStatistics] = useState<AuditLogStatistics | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(20);
  const [filterAction, setFilterAction] = useState<string>('');
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);
  const [detailDialogOpen, setDetailDialogOpen] = useState(false);
  const [clearDialogOpen, setClearDialogOpen] = useState(false);

  // 获取日志列表
  const fetchLogs = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await auditLogsApi.getAll(rowsPerPage);
      setLogs(result.logs);
    } catch (err) {
      setError('获取操作日志失败');
      console.error(err);
    } finally {
      setLoading(false);
    }
  }, [rowsPerPage]);

  // 获取统计信息
  const fetchStatistics = useCallback(async () => {
    try {
      const stats = await auditLogsApi.getStatistics();
      setStatistics(stats);
    } catch (err) {
      console.error('获取统计信息失败:', err);
    }
  }, []);

  // 按操作类型筛选
  const fetchByAction = useCallback(async (action: string) => {
    if (!action) {
      fetchLogs();
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const result = await auditLogsApi.getByAction(action as AuditAction, 100);
      setLogs(result.logs);
    } catch (err) {
      setError('获取操作日志失败');
      console.error(err);
    } finally {
      setLoading(false);
    }
  }, [fetchLogs]);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      fetchLogs();
      fetchStatistics();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchLogs, fetchStatistics]);

  // 刷新
  const handleRefresh = () => {
    if (filterAction) {
      fetchByAction(filterAction);
    } else {
      fetchLogs();
    }
    fetchStatistics();
  };

  // 筛选变化
  const handleFilterChange = (event: { target: { value: string } }) => {
    const action = event.target.value;
    setFilterAction(action);
    setPage(0);
    fetchByAction(action);
  };

  // 查看详情
  const handleViewDetail = (log: AuditLog) => {
    setSelectedLog(log);
    setDetailDialogOpen(true);
  };

  // 清除日志
  const handleClearLogs = async () => {
    try {
      await auditLogsApi.clear();
      setClearDialogOpen(false);
      fetchLogs();
      fetchStatistics();
    } catch (err) {
      setError('清除日志失败');
      console.error(err);
    }
  };

  // 格式化时间
  const formatTime = (timestamp: string) => {
    const date = new Date(timestamp);
    return date.toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  // 获取操作类型颜色
  const getActionColor = (action: AuditAction): 'success' | 'warning' | 'info' | 'error' | 'primary' | 'default' => {
    const color = actionColors[action];
    if (color === 'success' || color === 'warning' || color === 'info' || color === 'error' || color === 'primary') {
      return color;
    }
    return 'default';
  };

  // 分页后的数据
  const paginatedLogs = logs.slice(page * rowsPerPage, page * rowsPerPage + rowsPerPage);

  return (
    <Box sx={{ p: 2 }}>
      {/* 统计卡片 */}
      {statistics && (
        <Box sx={{ display: 'flex', gap: 2, mb: 3, flexWrap: 'wrap' }}>
          <Card sx={{ minWidth: 150, flex: 1 }}>
            <CardContent>
              <Typography color="text.secondary" variant="body2">
                总操作数
              </Typography>
              <Typography variant="h4">{statistics.totalCount}</Typography>
            </CardContent>
          </Card>
          <Card sx={{ minWidth: 150, flex: 1 }}>
            <CardContent>
              <Typography color="text.secondary" variant="body2">
                今日操作
              </Typography>
              <Typography variant="h4">{statistics.todayCount}</Typography>
            </CardContent>
          </Card>
          <Card sx={{ minWidth: 150, flex: 1 }}>
            <CardContent>
              <Typography color="text.secondary" variant="body2">
                最近1小时
              </Typography>
              <Typography variant="h4">{statistics.lastHourCount}</Typography>
            </CardContent>
          </Card>
        </Box>
      )}

      {/* 工具栏 */}
      <Box sx={{ display: 'flex', gap: 2, mb: 2, alignItems: 'center', flexWrap: 'wrap' }}>
        <FormControl size="small" sx={{ minWidth: 150 }}>
          <InputLabel>操作类型</InputLabel>
          <Select
            value={filterAction}
            label="操作类型"
            onChange={handleFilterChange}
          >
            <MenuItem value="">全部</MenuItem>
            {Object.entries(actionLabels).map(([key, label]) => (
              <MenuItem key={key} value={key}>
                {label}
              </MenuItem>
            ))}
          </Select>
        </FormControl>

        <Button
          variant="outlined"
          startIcon={<RefreshIcon />}
          onClick={handleRefresh}
        >
          刷新
        </Button>

        <Button
          variant="outlined"
          color="error"
          startIcon={<DeleteIcon />}
          onClick={() => setClearDialogOpen(true)}
        >
          清除日志
        </Button>
      </Box>

      {/* 错误提示 */}
      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}

      {/* 日志表格 */}
      <TableContainer component={Paper}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>时间</TableCell>
              <TableCell>操作类型</TableCell>
              <TableCell>描述</TableCell>
              <TableCell>床位</TableCell>
              <TableCell>患者</TableCell>
              <TableCell>规则</TableCell>
              <TableCell align="center">操作</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {loading ? (
              Array.from({ length: 5 }).map((_, index) => (
                <TableRow key={index}>
                  <TableCell><Skeleton width={100} /></TableCell>
                  <TableCell><Skeleton width={80} /></TableCell>
                  <TableCell><Skeleton width={200} /></TableCell>
                  <TableCell><Skeleton width={50} /></TableCell>
                  <TableCell><Skeleton width={50} /></TableCell>
                  <TableCell><Skeleton width={50} /></TableCell>
                  <TableCell><Skeleton width={30} /></TableCell>
                </TableRow>
              ))
            ) : paginatedLogs.length === 0 ? (
              <TableRow>
                <TableCell colSpan={7} align="center">
                  <Typography color="text.secondary" sx={{ py: 4 }}>
                    暂无操作日志
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              paginatedLogs.map((log) => (
                <TableRow key={log.id} hover>
                  <TableCell>
                    <Typography variant="body2" noWrap>
                      {formatTime(log.timestamp)}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    <Chip
                      label={actionLabels[log.action] || log.action}
                      size="small"
                      color={getActionColor(log.action)}
                    />
                  </TableCell>
                  <TableCell>
                    <Typography variant="body2" noWrap sx={{ maxWidth: 300 }}>
                      {log.description}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    {log.bedId && (
                      <Chip
                        icon={<BedIcon />}
                        label={log.bedId}
                        size="small"
                        variant="outlined"
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    {log.patientId && (
                      <Chip
                        icon={<PersonIcon />}
                        label={log.patientId}
                        size="small"
                        variant="outlined"
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    {log.ruleId && (
                      <Chip
                        icon={<RuleIcon />}
                        label={log.ruleId}
                        size="small"
                        variant="outlined"
                      />
                    )}
                  </TableCell>
                  <TableCell align="center">
                    <Tooltip title="查看详情">
                      <IconButton
                        size="small"
                        onClick={() => handleViewDetail(log)}
                      >
                        <InfoIcon fontSize="small" />
                      </IconButton>
                    </Tooltip>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
        <TablePagination
          component="div"
          count={logs.length}
          page={page}
          onPageChange={(_, newPage) => setPage(newPage)}
          rowsPerPage={rowsPerPage}
          onRowsPerPageChange={(event) => {
            setRowsPerPage(parseInt(event.target.value, 10));
            setPage(0);
          }}
          rowsPerPageOptions={[10, 20, 50, 100]}
          labelRowsPerPage="每页行数："
          labelDisplayedRows={({ from, to, count }) =>
            `${from}-${to} 共 ${count !== -1 ? count : '超过 ' + to} 条`
          }
        />
      </TableContainer>

      {/* 详情对话框 */}
      <Dialog
        open={detailDialogOpen}
        onClose={() => setDetailDialogOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>操作详情</DialogTitle>
        <DialogContent>
          {selectedLog && (
            <Box sx={{ pt: 1 }}>
              <Typography variant="subtitle2" color="text.secondary">
                日志 ID
              </Typography>
              <Typography variant="body2" sx={{ mb: 2 }}>
                {selectedLog.id}
              </Typography>

              <Typography variant="subtitle2" color="text.secondary">
                操作类型
              </Typography>
              <Chip
                label={actionLabels[selectedLog.action] || selectedLog.action}
                size="small"
                color={getActionColor(selectedLog.action)}
                sx={{ mb: 2 }}
              />

              <Typography variant="subtitle2" color="text.secondary">
                时间
              </Typography>
              <Typography variant="body2" sx={{ mb: 2 }}>
                {new Date(selectedLog.timestamp).toLocaleString('zh-CN')}
              </Typography>

              <Typography variant="subtitle2" color="text.secondary">
                描述
              </Typography>
              <Typography variant="body2" sx={{ mb: 2 }}>
                {selectedLog.description}
              </Typography>

              {selectedLog.bedId && (
                <>
                  <Typography variant="subtitle2" color="text.secondary">
                    床位 ID
                  </Typography>
                  <Typography variant="body2" sx={{ mb: 2 }}>
                    {selectedLog.bedId}
                  </Typography>
                </>
              )}

              {selectedLog.patientId && (
                <>
                  <Typography variant="subtitle2" color="text.secondary">
                    患者 ID
                  </Typography>
                  <Typography variant="body2" sx={{ mb: 2 }}>
                    {selectedLog.patientId}
                  </Typography>
                </>
              )}

              {selectedLog.ruleId && (
                <>
                  <Typography variant="subtitle2" color="text.secondary">
                    规则 ID
                  </Typography>
                  <Typography variant="body2" sx={{ mb: 2 }}>
                    {selectedLog.ruleId}
                  </Typography>
                </>
              )}

              {selectedLog.details && (
                <>
                  <Typography variant="subtitle2" color="text.secondary">
                    详细信息
                  </Typography>
                  <Paper variant="outlined" sx={{ p: 1, mt: 1, mb: 2 }}>
                    <Typography
                      variant="body2"
                      component="pre"
                      sx={{
                        whiteSpace: 'pre-wrap',
                        wordBreak: 'break-all',
                        m: 0,
                        fontFamily: 'monospace',
                        fontSize: '0.85rem',
                      }}
                    >
                      {JSON.stringify(JSON.parse(selectedLog.details), null, 2)}
                    </Typography>
                  </Paper>
                </>
              )}

              {selectedLog.ipAddress && (
                <>
                  <Typography variant="subtitle2" color="text.secondary">
                    IP 地址
                  </Typography>
                  <Typography variant="body2" sx={{ mb: 2 }}>
                    {selectedLog.ipAddress}
                  </Typography>
                </>
              )}
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDetailDialogOpen(false)}>关闭</Button>
        </DialogActions>
      </Dialog>

      {/* 清除确认对话框 */}
      <Dialog
        open={clearDialogOpen}
        onClose={() => setClearDialogOpen(false)}
      >
        <DialogTitle>确认清除</DialogTitle>
        <DialogContent>
          <Typography>
            确定要清除所有操作日志吗？此操作不可撤销。
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setClearDialogOpen(false)}>取消</Button>
          <Button color="error" onClick={handleClearLogs}>
            确认清除
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
};

export default AuditLogPanel;

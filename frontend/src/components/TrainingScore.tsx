import { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  LinearProgress,
  Chip,
  Divider,
  List,
  ListItem,
  ListItemText,
  ListItemIcon,
  IconButton,
  Alert,
  Skeleton,
  Button,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
} from '@mui/material';
import {
  EmojiEvents as TrophyIcon,
  CheckCircle as CheckIcon,
  Cancel as CrossIcon,
  Timer as TimerIcon,
  TrendingUp as TrendingUpIcon,
  TrendingDown as TrendingDownIcon,
  Refresh as RefreshIcon,
  History as HistoryIcon,
  Star as StarIcon,
  Close as CloseIcon,
} from '@mui/icons-material';
import { simulationApi, type SimulationScore, type OperationRecord, type Scenario } from '../api/simulation';

interface TrainingScoreProps {
  scenario: Scenario | null;
  isSimulationMode: boolean;
  onStop?: () => void;
  onReset?: () => void;
}

// 等级颜色映射
const gradeColors: Record<string, 'success' | 'primary' | 'warning' | 'error' | 'default'> = {
  A: 'success',
  B: 'primary',
  C: 'warning',
  D: 'error',
  F: 'error',
};

// 等级描述
const gradeDescriptions: Record<string, string> = {
  A: '优秀！完美掌握了隔离规则。',
  B: '良好！基本掌握了隔离规则。',
  C: '中等！需要加强对隔离规则的理解。',
  D: '及格！建议重新学习隔离规则。',
  F: '不及格！请重新学习隔离规则后再尝试。',
};

// 操作类型中文映射
const operationTypeLabels: Record<string, string> = {
  assign: '分配患者',
  remove: '移除患者',
  update_status: '更新床位状态',
  update_patient: '更新患者信息',
  load_scenario: '加载场景',
};

// 操作类型颜色映射
const operationTypeColors: Record<string, 'primary' | 'success' | 'warning' | 'error' | 'default'> = {
  assign: 'primary',
  remove: 'warning',
  update_status: 'default',
  update_patient: 'default',
  load_scenario: 'default',
};

function TrainingScore({ scenario, isSimulationMode, onStop, onReset }: TrainingScoreProps) {
  const [score, setScore] = useState<SimulationScore | null>(null);
  const [timeUsed, setTimeUsed] = useState(0);
  const [operations, setOperations] = useState<OperationRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [historyDialogOpen, setHistoryDialogOpen] = useState(false);
  const [summaryDialogOpen, setSummaryDialogOpen] = useState(false);

  // 获取分数
  const fetchScore = useCallback(async () => {
    if (!isSimulationMode) return;

    try {
      setLoading(true);
      setError(null);
      const result = await simulationApi.getScore();
      setScore(result.score);
      setTimeUsed(result.timeUsed);
    } catch (err) {
      setError('获取分数失败');
      console.error('Failed to fetch score:', err);
    } finally {
      setLoading(false);
    }
  }, [isSimulationMode]);

  // 获取操作历史
  const fetchOperations = useCallback(async () => {
    if (!isSimulationMode) return;

    try {
      const result = await simulationApi.getOperations();
      setOperations(result);
    } catch (err) {
      console.error('Failed to fetch operations:', err);
    }
  }, [isSimulationMode]);

  // 定时刷新分数
  useEffect(() => {
    if (!isSimulationMode) {
      // 使用 setTimeout 延迟 setState 避免级联渲染
      const timer = setTimeout(() => {
        setScore(null);
        setTimeUsed(0);
        setOperations([]);
      }, 0);
      return () => clearTimeout(timer);
    }

    fetchScore();
    fetchOperations();

    // 每 5 秒刷新一次分数
    const interval = setInterval(fetchScore, 5000);
    return () => clearInterval(interval);
  }, [isSimulationMode, fetchScore, fetchOperations]);

  // 格式化时间
  const formatTime = (seconds: number): string => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  };

  // 计算进度百分比
  const calculateProgress = (): number => {
    if (!scenario || !score) return 0;
    const maxPossiblePoints = scenario.objectives.reduce((sum, obj) => sum + obj.points, 0) + 50;
    return Math.min(100, Math.max(0, (score.totalPoints / maxPossiblePoints) * 100));
  };

  // 结束培训
  const handleStop = async () => {
    try {
      await simulationApi.stop();
      setSummaryDialogOpen(true);
      onStop?.();
    } catch (err) {
      setError('结束培训失败');
      console.error('Failed to stop simulation:', err);
    }
  };

  // 重置场景
  const handleReset = async () => {
    try {
      await simulationApi.reset();
      fetchScore();
      fetchOperations();
      onReset?.();
    } catch (err) {
      setError('重置场景失败');
      console.error('Failed to reset simulation:', err);
    }
  };

  // 未启动模拟模式时的提示
  if (!isSimulationMode) {
    return (
      <Box sx={{ p: 2 }}>
        <Alert severity="info" icon={<TrophyIcon />}>
          请选择一个培训场景开始学习隔离规则
        </Alert>
      </Box>
    );
  }

  // 加载中
  if (loading && !score) {
    return (
      <Box sx={{ p: 2 }}>
        <Skeleton variant="text" width="60%" height={40} />
        <Skeleton variant="rectangular" height={100} sx={{ mt: 2, borderRadius: 1 }} />
        <Skeleton variant="text" width="80%" height={30} sx={{ mt: 2 }} />
      </Box>
    );
  }

  return (
    <Box sx={{ p: 2, height: '100%', overflow: 'auto' }}>
      {/* 错误提示 */}
      {error && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError(null)}>
          {error}
        </Alert>
      )}

      {/* 当前分数卡片 */}
      <Card sx={{ mb: 2, background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)', color: 'white' }}>
        <CardContent>
          <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
              <StarIcon />
              <Typography variant="h6">当前分数</Typography>
            </Box>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
              <TimerIcon fontSize="small" />
              <Typography variant="body2">{formatTime(timeUsed)}</Typography>
            </Box>
          </Box>

          <Typography variant="h2" sx={{ textAlign: 'center', fontWeight: 'bold', mb: 1 }}>
            {score?.totalPoints ?? 0}
          </Typography>

          {/* 进度条 */}
          <LinearProgress
            variant="determinate"
            value={calculateProgress()}
            sx={{
              height: 8,
              borderRadius: 4,
              bgcolor: 'rgba(255,255,255,0.3)',
              '& .MuiLinearProgress-bar': {
                bgcolor: 'white',
                borderRadius: 4,
              },
            }}
          />

          {/* 等级显示 */}
          {score && (
            <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'center', mt: 2 }}>
              <Chip
                label={`等级: ${score.grade}`}
                color={gradeColors[score.grade]}
                sx={{ fontWeight: 'bold', fontSize: '1rem', py: 2 }}
              />
            </Box>
          )}
        </CardContent>
      </Card>

      {/* 分数详情 */}
      {score && (
        <Card sx={{ mb: 2 }}>
          <CardContent>
            <Typography variant="subtitle2" sx={{ color: 'text.secondary', mb: 1 }}>
              分数详情
            </Typography>
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <TrendingUpIcon color="success" fontSize="small" />
                  <Typography variant="body2">目标得分</Typography>
                </Box>
                <Typography variant="body2" sx={{ color: 'success.main', fontWeight: 'bold' }}>
                  +{score.objectivePoints}
                </Typography>
              </Box>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <TrendingUpIcon color="success" fontSize="small" />
                  <Typography variant="body2">操作得分</Typography>
                </Box>
                <Typography variant="body2" sx={{ color: 'success.main', fontWeight: 'bold' }}>
                  +{score.operationPoints}
                </Typography>
              </Box>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <TrendingDownIcon color="error" fontSize="small" />
                  <Typography variant="body2">惩罚扣分</Typography>
                </Box>
                <Typography variant="body2" sx={{ color: 'error.main', fontWeight: 'bold' }}>
                  -{score.penaltyPoints}
                </Typography>
              </Box>
              <Divider sx={{ my: 1 }} />
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Typography variant="body2">操作次数</Typography>
                <Typography variant="body2">{score.operationsCount}</Typography>
              </Box>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Typography variant="body2">当前冲突</Typography>
                <Typography variant="body2" color={score.conflictsCreated > 0 ? 'error.main' : 'success.main'}>
                  {score.conflictsCreated}
                </Typography>
              </Box>
            </Box>
          </CardContent>
        </Card>
      )}

      {/* 目标完成情况 */}
      {score && score.objectives.length > 0 && (
        <Card sx={{ mb: 2 }}>
          <CardContent>
            <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 1 }}>
              <Typography variant="subtitle2" sx={{ color: 'text.secondary' }}>
                培训目标
              </Typography>
              <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                {score.objectives.filter((o) => o.achieved).length}/{score.objectives.length} 完成
              </Typography>
            </Box>
            <List dense disablePadding>
              {score.objectives.map((obj) => (
                <ListItem
                  key={obj.id}
                  sx={{
                    px: 0,
                    py: 0.5,
                    bgcolor: obj.achieved ? 'success.lighter' : 'action.hover',
                    borderRadius: 1,
                    mb: 0.5,
                  }}
                >
                  <ListItemIcon sx={{ minWidth: 32 }}>
                    {obj.achieved ? (
                      <CheckIcon color="success" fontSize="small" />
                    ) : (
                      <CrossIcon color="disabled" fontSize="small" />
                    )}
                  </ListItemIcon>
                  <ListItemText
                    primary={obj.description}
                    secondary={obj.achieved ? `+${obj.points}分` : '未完成'}
                  />
                </ListItem>
              ))}
            </List>
          </CardContent>
        </Card>
      )}

      {/* 操作历史按钮 */}
      <Button
        fullWidth
        variant="outlined"
        startIcon={<HistoryIcon />}
        onClick={() => setHistoryDialogOpen(true)}
        sx={{ mb: 2 }}
      >
        查看操作历史 ({operations.length})
      </Button>

      {/* 操作按钮 */}
      <Box sx={{ display: 'flex', gap: 1 }}>
        <Button
          fullWidth
          variant="outlined"
          color="warning"
          startIcon={<RefreshIcon />}
          onClick={handleReset}
        >
          重置
        </Button>
        <Button
          fullWidth
          variant="contained"
          color="error"
          onClick={handleStop}
        >
          结束培训
        </Button>
      </Box>

      {/* 操作历史对话框 */}
      <Dialog
        open={historyDialogOpen}
        onClose={() => setHistoryDialogOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>
          <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
            <Typography variant="h6">操作历史</Typography>
            <IconButton size="small" onClick={() => setHistoryDialogOpen(false)}>
              <CloseIcon />
            </IconButton>
          </Box>
        </DialogTitle>
        <DialogContent dividers>
          {operations.length === 0 ? (
            <Alert severity="info">暂无操作记录</Alert>
          ) : (
            <List dense>
              {operations.map((op, index) => (
                <ListItem
                  key={op.id || index}
                  sx={{
                    bgcolor: 'action.hover',
                    borderRadius: 1,
                    mb: 1,
                  }}
                >
                  <ListItemIcon sx={{ minWidth: 32 }}>
                    <Chip
                      label={op.points > 0 ? `+${op.points}` : op.points}
                      size="small"
                      color={op.points > 0 ? 'success' : op.points < 0 ? 'error' : 'default'}
                    />
                  </ListItemIcon>
                  <ListItemText
                    primary={
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        <Chip
                          label={operationTypeLabels[op.type] || op.type}
                          size="small"
                          color={operationTypeColors[op.type] || 'default'}
                          variant="outlined"
                        />
                        <Typography variant="body2">{op.details}</Typography>
                      </Box>
                    }
                    secondary={
                      <Box sx={{ display: 'flex', gap: 2, mt: 0.5 }}>
                        <Typography variant="caption" color="text.secondary">
                          {new Date(op.timestamp).toLocaleTimeString()}
                        </Typography>
                        {op.bedId && (
                          <Typography variant="caption" color="text.secondary">
                            床位: {op.bedId}
                          </Typography>
                        )}
                        {op.patientId && (
                          <Typography variant="caption" color="text.secondary">
                            患者: {op.patientId}
                          </Typography>
                        )}
                        <Typography
                          variant="caption"
                          color={op.conflicts > 0 ? 'error.main' : 'success.main'}
                        >
                          冲突: {op.conflicts}
                        </Typography>
                      </Box>
                    }
                  />
                </ListItem>
              ))}
            </List>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setHistoryDialogOpen(false)}>关闭</Button>
        </DialogActions>
      </Dialog>

      {/* 培训总结对话框 */}
      <Dialog
        open={summaryDialogOpen}
        onClose={() => setSummaryDialogOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <TrophyIcon color="primary" />
            <Typography variant="h6">培训完成</Typography>
          </Box>
        </DialogTitle>
        <DialogContent dividers>
          {score && (
            <Box>
              {/* 最终分数 */}
              <Box sx={{ textAlign: 'center', mb: 3 }}>
                <Typography variant="h3" sx={{ fontWeight: 'bold', color: 'primary.main' }}>
                  {score.totalPoints}
                </Typography>
                <Chip
                  label={`等级: ${score.grade}`}
                  color={gradeColors[score.grade]}
                  sx={{ mt: 1, fontWeight: 'bold' }}
                />
              </Box>

              {/* 评价 */}
              <Alert severity={score.grade === 'A' || score.grade === 'B' ? 'success' : score.grade === 'C' ? 'info' : 'warning'} sx={{ mb: 2 }}>
                {gradeDescriptions[score.grade]}
              </Alert>

              {/* 详细分数 */}
              <Card variant="outlined" sx={{ mb: 2 }}>
                <CardContent>
                  <Typography variant="subtitle2" gutterBottom>
                    分数明细
                  </Typography>
                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.5 }}>
                    <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Typography variant="body2">目标得分</Typography>
                      <Typography variant="body2" color="success.main">+{score.objectivePoints}</Typography>
                    </Box>
                    <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Typography variant="body2">操作得分</Typography>
                      <Typography variant="body2" color="success.main">+{score.operationPoints}</Typography>
                    </Box>
                    <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Typography variant="body2">惩罚扣分</Typography>
                      <Typography variant="body2" color="error.main">-{score.penaltyPoints}</Typography>
                    </Box>
                    <Divider sx={{ my: 1 }} />
                    <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Typography variant="body2">用时</Typography>
                      <Typography variant="body2">{formatTime(score.timeUsed)}</Typography>
                    </Box>
                    <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Typography variant="body2">操作次数</Typography>
                      <Typography variant="body2">{score.operationsCount}</Typography>
                    </Box>
                  </Box>
                </CardContent>
              </Card>

              {/* 目标完成情况 */}
              {score.objectives.length > 0 && (
                <Box>
                  <Typography variant="subtitle2" gutterBottom>
                    目标完成情况
                  </Typography>
                  <List dense>
                    {score.objectives.map((obj) => (
                      <ListItem key={obj.id} sx={{ px: 0 }}>
                        <ListItemIcon sx={{ minWidth: 32 }}>
                          {obj.achieved ? (
                            <CheckIcon color="success" />
                          ) : (
                            <CrossIcon color="error" />
                          )}
                        </ListItemIcon>
                        <ListItemText
                          primary={obj.description}
                          secondary={obj.achieved ? `+${obj.points}分` : '未完成'}
                        />
                      </ListItem>
                    ))}
                  </List>
                </Box>
              )}

              {/* 反馈 */}
              {score.feedback.length > 0 && (
                <Box sx={{ mt: 2 }}>
                  <Typography variant="subtitle2" gutterBottom>
                    反馈
                  </Typography>
                  {score.feedback.map((fb, index) => (
                    <Typography key={index} variant="body2" color="text.secondary" sx={{ mb: 0.5 }}>
                      - {fb}
                    </Typography>
                  ))}
                </Box>
              )}
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setSummaryDialogOpen(false)}>关闭</Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}

export default TrainingScore;

import { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Card,
  CardContent,
  CardActions,
  Typography,
  Button,
  Chip,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  IconButton,
  Tooltip,
  Alert,
  Skeleton,
  Divider,
} from '@mui/material';
import {
  PlayArrow as PlayIcon,
  Refresh as RefreshIcon,
  Info as InfoIcon,
  Close as CloseIcon,
  School as SchoolIcon,
  Timer as TimerIcon,
  EmojiEvents as TrophyIcon,
} from '@mui/icons-material';
import { simulationApi, type Scenario, type ScenarioObjective } from '../api/simulation';

interface ScenarioSelectorProps {
  onScenarioLoaded?: (scenario: Scenario) => void;
  onSimulationStart?: () => void;
  onSimulationStop?: () => void;
  onReset?: () => void;
}

// 难度颜色映射
const difficultyColors: Record<string, 'success' | 'warning' | 'error'> = {
  easy: 'success',
  medium: 'warning',
  hard: 'error',
};

// 难度中文映射
const difficultyLabels: Record<string, string> = {
  easy: '初级',
  medium: '中级',
  hard: '高级',
};

function ScenarioSelector({
  onScenarioLoaded,
  onSimulationStart,
  onSimulationStop,
  onReset,
}: ScenarioSelectorProps) {
  const [scenarios, setScenarios] = useState<Scenario[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedScenario, setSelectedScenario] = useState<Scenario | null>(null);
  const [detailDialogOpen, setDetailDialogOpen] = useState(false);
  const [currentScenario, setCurrentScenario] = useState<Scenario | null>(null);
  const [isSimulationMode, setIsSimulationMode] = useState(false);
  const [loadingScenario, setLoadingScenario] = useState<string | null>(null);

  // 加载场景列表
  const loadScenarios = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await simulationApi.getScenarios();
      setScenarios(data);
    } catch (err) {
      setError('加载场景列表失败');
      console.error('Failed to load scenarios:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  // 检查模拟状态
  const checkSimulationStatus = useCallback(async () => {
    try {
      const status = await simulationApi.getStatus();
      setIsSimulationMode(status.simulationMode);
      setCurrentScenario(status.currentScenario);
    } catch (err) {
      console.error('Failed to check simulation status:', err);
    }
  }, []);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      loadScenarios();
      checkSimulationStatus();
    }, 0);
    return () => clearTimeout(timer);
  }, [loadScenarios, checkSimulationStatus]);

  // 加载场景
  const handleLoadScenario = async (scenarioId: string) => {
    try {
      setLoadingScenario(scenarioId);
      setError(null);

      const result = await simulationApi.loadScenario(scenarioId);

      if (result.success) {
        setCurrentScenario(result.scenario);
        setIsSimulationMode(true);
        onScenarioLoaded?.(result.scenario);
        onSimulationStart?.();

        if (result.initialConflicts > 0) {
          console.log(`场景加载成功，初始冲突: ${result.initialConflicts}`);
        }
      }
    } catch (err) {
      setError('加载场景失败');
      console.error('Failed to load scenario:', err);
    } finally {
      setLoadingScenario(null);
    }
  };

  // 重置场景
  const handleReset = async () => {
    try {
      setError(null);
      await simulationApi.reset();
      onReset?.();
      await checkSimulationStatus();
    } catch (err) {
      setError('重置场景失败');
      console.error('Failed to reset scenario:', err);
    }
  };

  // 停止模拟
  const handleStopSimulation = async () => {
    try {
      setError(null);
      const result = await simulationApi.stop();
      setIsSimulationMode(false);
      setCurrentScenario(null);
      onSimulationStop?.();
      console.log('模拟结束，最终得分:', result.finalScore);
    } catch (err) {
      setError('停止模拟失败');
      console.error('Failed to stop simulation:', err);
    }
  };

  // 查看场景详情
  const handleViewDetails = (scenario: Scenario) => {
    setSelectedScenario(scenario);
    setDetailDialogOpen(true);
  };

  // 格式化时间限制
  const formatTimeLimit = (seconds: number): string => {
    if (seconds === 0) return '无限制';
    const minutes = Math.floor(seconds / 60);
    const secs = seconds % 60;
    if (minutes === 0) return `${secs}秒`;
    if (secs === 0) return `${minutes}分钟`;
    return `${minutes}分${secs}秒`;
  };

  // 渲染目标列表
  const renderObjectives = (objectives: ScenarioObjective[]) => (
    <Box sx={{ mt: 2 }}>
      <Typography variant="subtitle2" sx={{ color: 'text.secondary' }} gutterBottom>
        培训目标
      </Typography>
      {objectives.map((obj) => (
        <Box
          key={obj.id}
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1,
            mb: 1,
            p: 1,
            bgcolor: 'action.hover',
            borderRadius: 1,
          }}
        >
          <TrophyIcon fontSize="small" color={obj.optional ? 'disabled' : 'primary'} />
          <Typography variant="body2" sx={{ flex: 1 }}>
            {obj.description}
          </Typography>
          <Chip
            label={`${obj.points}分`}
            size="small"
            color={obj.optional ? 'default' : 'primary'}
            variant="outlined"
          />
        </Box>
      ))}
    </Box>
  );

  // 渲染加载骨架屏
  if (loading) {
    return (
      <Box sx={{ p: 2 }}>
        <Typography variant="h6" gutterBottom>
          <Skeleton width={150} />
        </Typography>
        {[1, 2, 3].map((i) => (
          <Card key={i} sx={{ mb: 2 }}>
            <CardContent>
              <Skeleton variant="text" width="60%" />
              <Skeleton variant="text" width="80%" />
              <Skeleton variant="rectangular" height={40} sx={{ mt: 1 }} />
            </CardContent>
          </Card>
        ))}
      </Box>
    );
  }

  return (
    <Box sx={{ p: 2, height: '100%', overflow: 'auto' }}>
      {/* 标题 */}
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 2 }}>
        <SchoolIcon color="primary" />
        <Typography variant="h6">培训模式</Typography>
      </Box>

      {/* 错误提示 */}
      {error && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError(null)}>
          {error}
        </Alert>
      )}

      {/* 当前场景状态 */}
      {isSimulationMode && currentScenario && (
        <Alert
          severity="info"
          sx={{ mb: 2 }}
          action={
            <Box sx={{ display: 'flex', gap: 1 }}>
              <Tooltip title="重置场景">
                <IconButton size="small" onClick={handleReset}>
                  <RefreshIcon />
                </IconButton>
              </Tooltip>
              <Tooltip title="结束培训">
                <IconButton size="small" onClick={handleStopSimulation}>
                  <CloseIcon />
                </IconButton>
              </Tooltip>
            </Box>
          }
        >
          <Typography variant="body2">
            当前场景: <strong>{currentScenario.name}</strong>
          </Typography>
        </Alert>
      )}

      {/* 场景列表 */}
      <Typography variant="subtitle2" sx={{ color: 'text.secondary' }} gutterBottom>
        选择培训场景
      </Typography>

      {scenarios.length === 0 ? (
        <Alert severity="warning">暂无可用场景</Alert>
      ) : (
        scenarios.map((scenario) => (
          <Card
            key={scenario.id}
            sx={{
              mb: 2,
              border: currentScenario?.id === scenario.id ? 2 : 0,
              borderColor: 'primary.main',
            }}
          >
            <CardContent sx={{ pb: 1 }}>
              {/* 场景名称和难度 */}
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                <Typography variant="subtitle1" sx={{ flex: 1 }}>
                  {scenario.name}
                </Typography>
                <Chip
                  label={difficultyLabels[scenario.difficulty] || scenario.difficulty}
                  size="small"
                  color={difficultyColors[scenario.difficulty]}
                />
              </Box>

              {/* 场景描述 */}
              <Typography variant="body2" sx={{ color: 'text.secondary', mb: 1 }}>
                {scenario.description.length > 80
                  ? `${scenario.description.substring(0, 80)}...`
                  : scenario.description}
              </Typography>

              {/* 场景信息 */}
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, flexWrap: 'wrap' }}>
                {/* 网格大小 */}
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
                  <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                    网格: {scenario.gridConfig?.rows || '?'}×{scenario.gridConfig?.cols || '?'}
                  </Typography>
                </Box>

                {/* 患者数量 */}
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
                  <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                    患者: {(scenario.metadata?.patientCount as number) || scenario.patients?.length || 0}
                  </Typography>
                </Box>

                {/* 时间限制 */}
                {scenario.timeLimit > 0 && (
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
                    <TimerIcon fontSize="inherit" color="disabled" />
                    <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                      {formatTimeLimit(scenario.timeLimit)}
                    </Typography>
                  </Box>
                )}

                {/* 目标数量 */}
                <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                  目标: {(scenario.metadata?.objectiveCount as number) || scenario.objectives?.length || 0}
                </Typography>
              </Box>
            </CardContent>

            <CardActions sx={{ pt: 0, px: 2, pb: 2 }}>
              <Button
                size="small"
                startIcon={<InfoIcon />}
                onClick={() => handleViewDetails(scenario)}
              >
                详情
              </Button>
              <Button
                size="small"
                variant="contained"
                color="primary"
                startIcon={<PlayIcon />}
                onClick={() => handleLoadScenario(scenario.id)}
                disabled={loadingScenario === scenario.id || (isSimulationMode && currentScenario?.id !== scenario.id)}
              >
                {loadingScenario === scenario.id ? '加载中...' : '开始培训'}
              </Button>
            </CardActions>
          </Card>
        ))
      )}

      {/* 场景详情对话框 */}
      <Dialog
        open={detailDialogOpen}
        onClose={() => setDetailDialogOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        {selectedScenario && (
          <>
            <DialogTitle>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                <Typography variant="h6" sx={{ flex: 1 }}>
                  {selectedScenario.name}
                </Typography>
                <Chip
                  label={difficultyLabels[selectedScenario.difficulty] || selectedScenario.difficulty}
                  size="small"
                  color={difficultyColors[selectedScenario.difficulty]}
                />
              </Box>
            </DialogTitle>
            <DialogContent dividers>
              {/* 场景描述 */}
              <Typography variant="body1" sx={{ mb: 2 }}>
                {selectedScenario.description}
              </Typography>

              <Divider sx={{ my: 2 }} />

              {/* 场景配置 */}
              <Box sx={{ display: 'flex', gap: 3, flexWrap: 'wrap' }}>
                <Box>
                  <Typography variant="subtitle2" sx={{ color: 'text.secondary' }}>
                    网格大小
                  </Typography>
                  <Typography variant="body1">
                    {selectedScenario.gridConfig?.rows || '?'} × {selectedScenario.gridConfig?.cols || '?'}
                  </Typography>
                </Box>
                <Box>
                  <Typography variant="subtitle2" sx={{ color: 'text.secondary' }}>
                    患者数量
                  </Typography>
                  <Typography variant="body1">
                    {selectedScenario.patients?.length || 0} 位
                  </Typography>
                </Box>
                <Box>
                  <Typography variant="subtitle2" sx={{ color: 'text.secondary' }}>
                    时间限制
                  </Typography>
                  <Typography variant="body1">
                    {formatTimeLimit(selectedScenario.timeLimit)}
                  </Typography>
                </Box>
              </Box>

              {/* 患者列表 */}
              {selectedScenario.patients && selectedScenario.patients.length > 0 && (
                <Box sx={{ mt: 2 }}>
                  <Typography variant="subtitle2" sx={{ color: 'text.secondary' }} gutterBottom>
                    患者列表
                  </Typography>
                  {selectedScenario.patients.map((patient) => (
                    <Box
                      key={patient.id}
                      sx={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 1,
                        mb: 1,
                        p: 1,
                        bgcolor: 'action.hover',
                        borderRadius: 1,
                      }}
                    >
                      <Typography variant="body2" sx={{ flex: 1 }}>
                        {patient.name}
                      </Typography>
                      {patient.infectionTypes && patient.infectionTypes.length > 0 && (
                        <Chip
                          label={patient.infectionTypes.join(', ')}
                          size="small"
                          color="error"
                          variant="outlined"
                        />
                      )}
                      {patient.immuneStatus !== 'normal' && (
                        <Chip
                          label="免疫抑制"
                          size="small"
                          color="warning"
                          variant="outlined"
                        />
                      )}
                    </Box>
                  ))}
                </Box>
              )}

              {/* 目标列表 */}
              {selectedScenario.objectives && renderObjectives(selectedScenario.objectives)}
            </DialogContent>
            <DialogActions>
              <Button onClick={() => setDetailDialogOpen(false)}>关闭</Button>
              <Button
                variant="contained"
                color="primary"
                startIcon={<PlayIcon />}
                onClick={() => {
                  setDetailDialogOpen(false);
                  handleLoadScenario(selectedScenario.id);
                }}
                disabled={isSimulationMode && currentScenario?.id !== selectedScenario.id}
              >
                开始培训
              </Button>
            </DialogActions>
          </>
        )}
      </Dialog>
    </Box>
  );
}

export default ScenarioSelector;

import { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Card,
  CardContent,
  Typography,
  Switch,
  IconButton,
  Button,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  Chip,
  Stack,
  Divider,
  Alert,
  Snackbar,
  Tooltip,
  Collapse,
  Grid,
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import EditIcon from '@mui/icons-material/Edit';
import AddIcon from '@mui/icons-material/Add';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import ExpandLessIcon from '@mui/icons-material/ExpandLess';
import RuleIcon from '@mui/icons-material/Gavel';
import SaveIcon from '@mui/icons-material/Save';
import rulesApi from '../api/rules';
import type {
  Rule,
  CreateRuleRequest,
  UpdateRuleRequest,
  RuleType,
  InfectionType,
  InfectionStatus,
  ImmuneStatus,
  RuleStatistics,
} from '../api/rules';

// 规则类型标签
const RULE_TYPE_LABELS: Record<RuleType, string> = {
  distance: '距离约束',
  zone: '区域约束',
  adjacency: '相邻约束',
  exclusive: '排他约束',
};

// 规则类型颜色
const RULE_TYPE_COLORS: Record<RuleType, 'primary' | 'secondary' | 'success' | 'warning'> = {
  distance: 'primary',
  zone: 'secondary',
  adjacency: 'success',
  exclusive: 'warning',
};

// 感染类型标签
const INFECTION_TYPE_LABELS: Record<InfectionType, string> = {
  '': '无',
  MRSA: 'MRSA（耐甲氧西林金黄色葡萄球菌）',
  VRE: 'VRE（耐万古霉素肠球菌）',
  CRE: 'CRE（耐碳青霉烯肠杆菌）',
  CDiff: '艰难梭菌',
  ESBL: 'ESBL（超广谱β-内酰胺酶）',
  MDR: '多重耐药菌',
  Other: '其他',
};

// 感染状态标签
const INFECTION_STATUS_LABELS: Record<InfectionStatus, string> = {
  '': '无',
  none: '无感染',
  suspected: '疑似感染',
  confirmed: '确诊感染',
  colonized: '感染定植',
  cleared: '已清除',
};

// 免疫状态标签
const IMMUNE_STATUS_LABELS: Record<ImmuneStatus, string> = {
  '': '无',
  normal: '正常',
  suppressed: '免疫抑制',
  compromised: '免疫缺陷',
};

// 生成规则 ID
function generateRuleId(): string {
  const timestamp = Date.now().toString(36).toUpperCase();
  return `RULE${timestamp}`;
}

function RulePanel() {
  const [rules, setRules] = useState<Rule[]>([]);
  const [statistics, setStatistics] = useState<RuleStatistics | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [expandedRules, setExpandedRules] = useState<Set<string>>(new Set());

  // 对话框状态
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [editDialogOpen, setEditDialogOpen] = useState(false);
  const [deleteConfirmOpen, setDeleteConfirmOpen] = useState(false);
  const [selectedRule, setSelectedRule] = useState<Rule | null>(null);

  // 表单状态
  const [formData, setFormData] = useState<CreateRuleRequest>({
    id: '',
    name: '',
    description: '',
    type: 'distance',
    condition: {
      infectionType: '',
      immuneStatus: '',
      infectionStatus: '',
      minDistance: 1,
      excludeZone: '',
      requireZone: '',
    },
    target: {
      immuneStatus: '',
      infectionStatus: '',
      infectionType: '',
    },
    priority: 5,
    enabled: true,
  });

  // 提示消息
  const [snackbar, setSnackbar] = useState<{ open: boolean; message: string; severity: 'success' | 'error' }>({
    open: false,
    message: '',
    severity: 'success',
  });

  // 加载规则列表
  const fetchRules = useCallback(async () => {
    try {
      setLoading(true);
      const [rulesData, statsData] = await Promise.all([
        rulesApi.getAll(),
        rulesApi.getStatistics(),
      ]);
      setRules(rulesData);
      setStatistics(statsData);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载规则失败');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      fetchRules();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchRules]);

  // 切换规则展开状态
  const toggleRuleExpand = (ruleId: string) => {
    setExpandedRules((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(ruleId)) {
        newSet.delete(ruleId);
      } else {
        newSet.add(ruleId);
      }
      return newSet;
    });
  };

  // 切换规则启用状态
  const handleToggleEnabled = async (ruleId: string) => {
    try {
      const updatedRule = await rulesApi.toggle(ruleId);
      setRules((prev) => prev.map((r) => (r.id === ruleId ? updatedRule : r)));
      setSnackbar({
        open: true,
        message: `规则 ${updatedRule.name} 已${updatedRule.enabled ? '启用' : '禁用'}`,
        severity: 'success',
      });
      // 更新统计信息
      const stats = await rulesApi.getStatistics();
      setStatistics(stats);
    } catch (err) {
      setSnackbar({
        open: true,
        message: err instanceof Error ? err.message : '切换规则状态失败',
        severity: 'error',
      });
    }
  };

  // 打开创建对话框
  const handleOpenCreateDialog = () => {
    setFormData({
      id: generateRuleId(),
      name: '',
      description: '',
      type: 'distance',
      condition: {
        infectionType: '',
        immuneStatus: '',
        infectionStatus: '',
        minDistance: 1,
        excludeZone: '',
        requireZone: '',
      },
      target: {
        immuneStatus: '',
        infectionStatus: '',
        infectionType: '',
      },
      priority: 5,
      enabled: true,
    });
    setCreateDialogOpen(true);
  };

  // 打开编辑对话框
  const handleOpenEditDialog = (rule: Rule) => {
    setSelectedRule(rule);
    setFormData({
      id: rule.id,
      name: rule.name,
      description: rule.description,
      type: rule.type,
      condition: { ...rule.condition },
      target: { ...rule.target },
      priority: rule.priority,
      enabled: rule.enabled,
    });
    setEditDialogOpen(true);
  };

  // 打开删除确认对话框
  const handleOpenDeleteConfirm = (rule: Rule) => {
    setSelectedRule(rule);
    setDeleteConfirmOpen(true);
  };

  // 创建规则
  const handleCreateRule = async () => {
    try {
      const newRule = await rulesApi.create(formData);
      setRules((prev) => [...prev, newRule]);
      setCreateDialogOpen(false);
      setSnackbar({
        open: true,
        message: `规则 ${newRule.name} 创建成功`,
        severity: 'success',
      });
      // 更新统计信息
      const stats = await rulesApi.getStatistics();
      setStatistics(stats);
    } catch (err) {
      setSnackbar({
        open: true,
        message: err instanceof Error ? err.message : '创建规则失败',
        severity: 'error',
      });
    }
  };

  // 更新规则
  const handleUpdateRule = async () => {
    if (!selectedRule) return;
    try {
      const updateData: UpdateRuleRequest = {
        name: formData.name,
        description: formData.description,
        type: formData.type,
        condition: formData.condition,
        target: formData.target,
        priority: formData.priority,
        enabled: formData.enabled,
      };
      const updatedRule = await rulesApi.update(selectedRule.id, updateData);
      setRules((prev) => prev.map((r) => (r.id === selectedRule.id ? updatedRule : r)));
      setEditDialogOpen(false);
      setSnackbar({
        open: true,
        message: `规则 ${updatedRule.name} 更新成功`,
        severity: 'success',
      });
    } catch (err) {
      setSnackbar({
        open: true,
        message: err instanceof Error ? err.message : '更新规则失败',
        severity: 'error',
      });
    }
  };

  // 删除规则
  const handleDeleteRule = async () => {
    if (!selectedRule) return;
    try {
      await rulesApi.delete(selectedRule.id);
      setRules((prev) => prev.filter((r) => r.id !== selectedRule.id));
      setDeleteConfirmOpen(false);
      setSnackbar({
        open: true,
        message: `规则 ${selectedRule.name} 已删除`,
        severity: 'success',
      });
      // 更新统计信息
      const stats = await rulesApi.getStatistics();
      setStatistics(stats);
    } catch (err) {
      setSnackbar({
        open: true,
        message: err instanceof Error ? err.message : '删除规则失败',
        severity: 'error',
      });
    }
  };

  // 保存规则到文件
  const handleSaveRules = async () => {
    try {
      await rulesApi.save();
      setSnackbar({
        open: true,
        message: '规则已保存到文件',
        severity: 'success',
      });
    } catch (err) {
      setSnackbar({
        open: true,
        message: err instanceof Error ? err.message : '保存规则失败',
        severity: 'error',
      });
    }
  };

  // 渲染规则条件描述
  const renderConditionDescription = (rule: Rule): string => {
    const parts: string[] = [];
    if (rule.condition.infectionType) {
      parts.push(`感染类型: ${INFECTION_TYPE_LABELS[rule.condition.infectionType]}`);
    }
    if (rule.condition.infectionStatus) {
      parts.push(`感染状态: ${INFECTION_STATUS_LABELS[rule.condition.infectionStatus]}`);
    }
    if (rule.condition.immuneStatus) {
      parts.push(`免疫状态: ${IMMUNE_STATUS_LABELS[rule.condition.immuneStatus]}`);
    }
    if (rule.condition.minDistance > 0) {
      parts.push(`最小距离: ${rule.condition.minDistance} 格`);
    }
    return parts.length > 0 ? parts.join('；') : '无条件';
  };

  // 渲染规则目标描述
  const renderTargetDescription = (rule: Rule): string => {
    const parts: string[] = [];
    if (rule.target.infectionType) {
      parts.push(`感染类型: ${INFECTION_TYPE_LABELS[rule.target.infectionType]}`);
    }
    if (rule.target.infectionStatus) {
      parts.push(`感染状态: ${INFECTION_STATUS_LABELS[rule.target.infectionStatus]}`);
    }
    if (rule.target.immuneStatus) {
      parts.push(`免疫状态: ${IMMUNE_STATUS_LABELS[rule.target.immuneStatus]}`);
    }
    return parts.length > 0 ? parts.join('；') : '无目标约束';
  };

  return (
    <Box sx={{ p: 2, height: '100%', overflow: 'auto' }}>
      {/* 统计信息 */}
      {statistics && (
        <Card sx={{ mb: 2 }}>
          <CardContent>
            <Typography variant="h6" gutterBottom>
              规则统计
            </Typography>
            <Grid container spacing={2}>
              <Grid size={3}>
                <Typography variant="body2" color="text.secondary">
                  总数
                </Typography>
                <Typography variant="h5">{statistics.totalCount}</Typography>
              </Grid>
              <Grid size={3}>
                <Typography variant="body2" color="text.secondary">
                  已启用
                </Typography>
                <Typography variant="h5" color="success.main">
                  {statistics.enabledCount}
                </Typography>
              </Grid>
              <Grid size={3}>
                <Typography variant="body2" color="text.secondary">
                  已禁用
                </Typography>
                <Typography variant="h5" color="text.disabled">
                  {statistics.disabledCount}
                </Typography>
              </Grid>
              <Grid size={3}>
                <Typography variant="body2" color="text.secondary">
                  类型数
                </Typography>
                <Typography variant="h5">{Object.keys(statistics.typeCounts).length}</Typography>
              </Grid>
            </Grid>
          </CardContent>
        </Card>
      )}

      {/* 操作按钮 */}
      <Stack direction="row" spacing={1} sx={{ mb: 2 }}>
        <Button
          variant="contained"
          startIcon={<AddIcon />}
          onClick={handleOpenCreateDialog}
        >
          新建规则
        </Button>
        <Button
          variant="outlined"
          startIcon={<SaveIcon />}
          onClick={handleSaveRules}
        >
          保存规则
        </Button>
      </Stack>

      {/* 错误提示 */}
      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}

      {/* 加载中 */}
      {loading && (
        <Typography color="text.secondary" sx={{ textAlign: 'center', py: 4 }}>
          加载中...
        </Typography>
      )}

      {/* 规则列表 */}
      {!loading && rules.length === 0 && (
        <Typography color="text.secondary" sx={{ textAlign: 'center', py: 4 }}>
          暂无规则，点击「新建规则」添加
        </Typography>
      )}

      {!loading && rules.length > 0 && (
        <Stack spacing={1}>
          {rules.map((rule) => (
            <Card
              key={rule.id}
              sx={{
                opacity: rule.enabled ? 1 : 0.6,
                border: rule.enabled ? '1px solid' : '1px dashed',
                borderColor: rule.enabled ? 'primary.main' : 'divider',
              }}
            >
              <CardContent sx={{ py: 1.5, '&:last-child': { pb: 1.5 } }}>
                {/* 规则头部 */}
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <RuleIcon color={rule.enabled ? 'primary' : 'disabled'} />
                  <Typography variant="subtitle1" sx={{ flex: 1, fontWeight: 'bold' }}>
                    {rule.name}
                  </Typography>
                  <Chip
                    label={RULE_TYPE_LABELS[rule.type]}
                    size="small"
                    color={RULE_TYPE_COLORS[rule.type]}
                    variant="outlined"
                  />
                  <Chip
                    label={`优先级 ${rule.priority}`}
                    size="small"
                    variant="outlined"
                  />
                  <Switch
                    checked={rule.enabled}
                    onChange={() => handleToggleEnabled(rule.id)}
                    size="small"
                  />
                  <IconButton size="small" onClick={() => toggleRuleExpand(rule.id)}>
                    {expandedRules.has(rule.id) ? <ExpandLessIcon /> : <ExpandMoreIcon />}
                  </IconButton>
                </Box>

                {/* 规则 ID 和描述 */}
                <Typography variant="caption" color="text.secondary">
                  ID: {rule.id}
                </Typography>
                {rule.description && (
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                    {rule.description}
                  </Typography>
                )}

                {/* 展开的详细信息 */}
                <Collapse in={expandedRules.has(rule.id)}>
                  <Divider sx={{ my: 1 }} />
                  <Grid container spacing={2}>
                    <Grid size={6}>
                      <Typography variant="body2" sx={{ fontWeight: 'bold' }}>
                        条件
                      </Typography>
                      <Typography variant="body2" color="text.secondary">
                        {renderConditionDescription(rule)}
                      </Typography>
                    </Grid>
                    <Grid size={6}>
                      <Typography variant="body2" sx={{ fontWeight: 'bold' }}>
                        约束目标
                      </Typography>
                      <Typography variant="body2" color="text.secondary">
                        {renderTargetDescription(rule)}
                      </Typography>
                    </Grid>
                  </Grid>
                  <Box sx={{ mt: 1, display: 'flex', justifyContent: 'flex-end', gap: 1 }}>
                    <Tooltip title="编辑">
                      <IconButton size="small" onClick={() => handleOpenEditDialog(rule)}>
                        <EditIcon />
                      </IconButton>
                    </Tooltip>
                    <Tooltip title="删除">
                      <IconButton size="small" color="error" onClick={() => handleOpenDeleteConfirm(rule)}>
                        <DeleteIcon />
                      </IconButton>
                    </Tooltip>
                  </Box>
                </Collapse>
              </CardContent>
            </Card>
          ))}
        </Stack>
      )}

      {/* 创建规则对话框 */}
      <Dialog open={createDialogOpen} onClose={() => setCreateDialogOpen(false)} maxWidth="md" fullWidth>
        <DialogTitle>新建隔离规则</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            <TextField
              label="规则 ID"
              value={formData.id}
              onChange={(e) => setFormData({ ...formData, id: e.target.value })}
              fullWidth
              size="small"
              disabled
            />
            <TextField
              label="规则名称"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              fullWidth
              size="small"
              required
            />
            <TextField
              label="规则描述"
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              fullWidth
              size="small"
              multiline
              rows={2}
            />
            <Grid container spacing={2}>
              <Grid size={6}>
                <FormControl fullWidth size="small">
                  <InputLabel>规则类型</InputLabel>
                  <Select
                    value={formData.type}
                    label="规则类型"
                    onChange={(e) => setFormData({ ...formData, type: e.target.value as RuleType })}
                  >
                    <MenuItem value="distance">距离约束</MenuItem>
                    <MenuItem value="zone">区域约束</MenuItem>
                    <MenuItem value="adjacency">相邻约束</MenuItem>
                    <MenuItem value="exclusive">排他约束</MenuItem>
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={6}>
                <TextField
                  label="优先级 (1-10)"
                  type="number"
                  value={formData.priority}
                  onChange={(e) => setFormData({ ...formData, priority: parseInt(e.target.value) || 5 })}
                  fullWidth
                  size="small"
                  slotProps={{ htmlInput: { min: 1, max: 10 } }}
                />
              </Grid>
            </Grid>

            <Typography variant="subtitle2" color="primary">
              条件（触发规则的患者属性）
            </Typography>
            <Grid container spacing={2}>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染类型</InputLabel>
                  <Select
                    value={formData.condition.infectionType}
                    label="感染类型"
                    onChange={(e) => setFormData({
                      ...formData,
                      condition: { ...formData.condition, infectionType: e.target.value as InfectionType },
                    })}
                  >
                    {Object.entries(INFECTION_TYPE_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染状态</InputLabel>
                  <Select
                    value={formData.condition.infectionStatus}
                    label="感染状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      condition: { ...formData.condition, infectionStatus: e.target.value as InfectionStatus },
                    })}
                  >
                    {Object.entries(INFECTION_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>免疫状态</InputLabel>
                  <Select
                    value={formData.condition.immuneStatus}
                    label="免疫状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      condition: { ...formData.condition, immuneStatus: e.target.value as ImmuneStatus },
                    })}
                  >
                    {Object.entries(IMMUNE_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
            </Grid>
            <TextField
              label="最小距离（格数）"
              type="number"
              value={formData.condition.minDistance}
              onChange={(e) => setFormData({
                ...formData,
                condition: { ...formData.condition, minDistance: parseInt(e.target.value) || 1 },
              })}
              fullWidth
              size="small"
              slotProps={{ htmlInput: { min: 0, max: 10 } }}
            />

            <Typography variant="subtitle2" color="secondary">
              约束目标（不能靠近的患者属性）
            </Typography>
            <Grid container spacing={2}>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染类型</InputLabel>
                  <Select
                    value={formData.target.infectionType}
                    label="感染类型"
                    onChange={(e) => setFormData({
                      ...formData,
                      target: { ...formData.target, infectionType: e.target.value as InfectionType },
                    })}
                  >
                    {Object.entries(INFECTION_TYPE_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染状态</InputLabel>
                  <Select
                    value={formData.target.infectionStatus}
                    label="感染状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      target: { ...formData.target, infectionStatus: e.target.value as InfectionStatus },
                    })}
                  >
                    {Object.entries(INFECTION_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>免疫状态</InputLabel>
                  <Select
                    value={formData.target.immuneStatus}
                    label="免疫状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      target: { ...formData.target, immuneStatus: e.target.value as ImmuneStatus },
                    })}
                  >
                    {Object.entries(IMMUNE_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
            </Grid>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCreateDialogOpen(false)}>取消</Button>
          <Button onClick={handleCreateRule} variant="contained" disabled={!formData.name}>
            创建
          </Button>
        </DialogActions>
      </Dialog>

      {/* 编辑规则对话框 */}
      <Dialog open={editDialogOpen} onClose={() => setEditDialogOpen(false)} maxWidth="md" fullWidth>
        <DialogTitle>编辑隔离规则</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            <TextField
              label="规则 ID"
              value={formData.id}
              fullWidth
              size="small"
              disabled
            />
            <TextField
              label="规则名称"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              fullWidth
              size="small"
              required
            />
            <TextField
              label="规则描述"
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              fullWidth
              size="small"
              multiline
              rows={2}
            />
            <Grid container spacing={2}>
              <Grid size={6}>
                <FormControl fullWidth size="small">
                  <InputLabel>规则类型</InputLabel>
                  <Select
                    value={formData.type}
                    label="规则类型"
                    onChange={(e) => setFormData({ ...formData, type: e.target.value as RuleType })}
                  >
                    <MenuItem value="distance">距离约束</MenuItem>
                    <MenuItem value="zone">区域约束</MenuItem>
                    <MenuItem value="adjacency">相邻约束</MenuItem>
                    <MenuItem value="exclusive">排他约束</MenuItem>
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={6}>
                <TextField
                  label="优先级 (1-10)"
                  type="number"
                  value={formData.priority}
                  onChange={(e) => setFormData({ ...formData, priority: parseInt(e.target.value) || 5 })}
                  fullWidth
                  size="small"
                  slotProps={{ htmlInput: { min: 1, max: 10 } }}
                />
              </Grid>
            </Grid>

            <Typography variant="subtitle2" color="primary">
              条件（触发规则的患者属性）
            </Typography>
            <Grid container spacing={2}>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染类型</InputLabel>
                  <Select
                    value={formData.condition.infectionType}
                    label="感染类型"
                    onChange={(e) => setFormData({
                      ...formData,
                      condition: { ...formData.condition, infectionType: e.target.value as InfectionType },
                    })}
                  >
                    {Object.entries(INFECTION_TYPE_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染状态</InputLabel>
                  <Select
                    value={formData.condition.infectionStatus}
                    label="感染状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      condition: { ...formData.condition, infectionStatus: e.target.value as InfectionStatus },
                    })}
                  >
                    {Object.entries(INFECTION_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>免疫状态</InputLabel>
                  <Select
                    value={formData.condition.immuneStatus}
                    label="免疫状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      condition: { ...formData.condition, immuneStatus: e.target.value as ImmuneStatus },
                    })}
                  >
                    {Object.entries(IMMUNE_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
            </Grid>
            <TextField
              label="最小距离（格数）"
              type="number"
              value={formData.condition.minDistance}
              onChange={(e) => setFormData({
                ...formData,
                condition: { ...formData.condition, minDistance: parseInt(e.target.value) || 1 },
              })}
              fullWidth
              size="small"
              slotProps={{ htmlInput: { min: 0, max: 10 } }}
            />

            <Typography variant="subtitle2" color="secondary">
              约束目标（不能靠近的患者属性）
            </Typography>
            <Grid container spacing={2}>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染类型</InputLabel>
                  <Select
                    value={formData.target.infectionType}
                    label="感染类型"
                    onChange={(e) => setFormData({
                      ...formData,
                      target: { ...formData.target, infectionType: e.target.value as InfectionType },
                    })}
                  >
                    {Object.entries(INFECTION_TYPE_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>感染状态</InputLabel>
                  <Select
                    value={formData.target.infectionStatus}
                    label="感染状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      target: { ...formData.target, infectionStatus: e.target.value as InfectionStatus },
                    })}
                  >
                    {Object.entries(INFECTION_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
              <Grid size={4}>
                <FormControl fullWidth size="small">
                  <InputLabel>免疫状态</InputLabel>
                  <Select
                    value={formData.target.immuneStatus}
                    label="免疫状态"
                    onChange={(e) => setFormData({
                      ...formData,
                      target: { ...formData.target, immuneStatus: e.target.value as ImmuneStatus },
                    })}
                  >
                    {Object.entries(IMMUNE_STATUS_LABELS).map(([value, label]) => (
                      <MenuItem key={value} value={value}>{label}</MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Grid>
            </Grid>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setEditDialogOpen(false)}>取消</Button>
          <Button onClick={handleUpdateRule} variant="contained" disabled={!formData.name}>
            保存
          </Button>
        </DialogActions>
      </Dialog>

      {/* 删除确认对话框 */}
      <Dialog open={deleteConfirmOpen} onClose={() => setDeleteConfirmOpen(false)}>
        <DialogTitle>确认删除</DialogTitle>
        <DialogContent>
          <Typography>
            确定要删除规则「{selectedRule?.name}」吗？此操作不可撤销。
          </Typography>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteConfirmOpen(false)}>取消</Button>
          <Button onClick={handleDeleteRule} variant="contained" color="error">
            删除
          </Button>
        </DialogActions>
      </Dialog>

      {/* 提示消息 */}
      <Snackbar
        open={snackbar.open}
        autoHideDuration={3000}
        onClose={() => setSnackbar({ ...snackbar, open: false })}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
      >
        <Alert severity={snackbar.severity} onClose={() => setSnackbar({ ...snackbar, open: false })}>
          {snackbar.message}
        </Alert>
      </Snackbar>
    </Box>
  );
}

export default RulePanel;

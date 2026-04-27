import React, { useState, useEffect, memo } from 'react';
import {
  Box,
  Card,
  CardContent,
  CardHeader,
  Typography,
  Chip,
  Button,
  Divider,
  List,
  ListItem,
  ListItemText,
  ListItemIcon,
  IconButton,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  Alert,
  CircularProgress,
} from '@mui/material';
import {
  Close as CloseIcon,
  Person as PersonIcon,
  Warning as WarningIcon,
  LocalHospital as HospitalIcon,
  Delete as DeleteIcon,
  Add as AddIcon,
} from '@mui/icons-material';
import { useGrid } from '../context/GridContext';
import { usePatients } from '../context/PatientContext';
import { useAlerts } from '../context/AlertContext';
import type { Bed } from '../api/beds';
import type { CreatePatientRequest } from '../api/patients';

interface BedDetailPanelProps {
  bed: Bed | null;
  onClose?: () => void;
}

const STATUS_LABELS: Record<string, string> = {
  empty: '空床位',
  occupied: '已占用',
  reserved: '预留',
  cleaning: '清洁中',
  maintenance: '维护中',
  blocked: '已封锁',
};

const STATUS_COLORS: Record<string, 'success' | 'primary' | 'warning' | 'secondary' | 'default' | 'error'> = {
  empty: 'success',
  occupied: 'primary',
  reserved: 'warning',
  cleaning: 'secondary',
  maintenance: 'default',
  blocked: 'error',
};

const INFECTION_LABELS: Record<string, string> = {
  none: '无感染',
  suspected: '疑似感染',
  confirmed: '确诊感染',
  cleared: '已清除',
  colonized: '定植',
};

const IMMUNE_LABELS: Record<string, string> = {
  normal: '免疫功能正常',
  suppressed: '免疫抑制',
  compromised: '免疫缺陷',
};

const SEVERITY_COLORS: Record<string, 'error' | 'warning' | 'info'> = {
  high: 'error',
  medium: 'warning',
  low: 'info',
};

const SEVERITY_LABELS: Record<string, string> = {
  high: '高风险',
  medium: '中风险',
  low: '低风险',
};

const BedDetailPanel: React.FC<BedDetailPanelProps> = ({ bed, onClose }) => {
  const { assignPatient, removePatient, refreshGrid } = useGrid();
  const { getUnassignedPatients, createPatient } = usePatients();
  const { getConflictsByBed, refreshAlerts } = useAlerts();

  const [assignDialogOpen, setAssignDialogOpen] = useState(false);
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [selectedPatientId, setSelectedPatientId] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [newPatient, setNewPatient] = useState<CreatePatientRequest>({
    name: '',
    infection_status: 'none',
    immune_status: 'normal',
  });

  const bedConflicts = bed ? getConflictsByBed(bed.id) : [];
  const unassignedPatients = getUnassignedPatients();

  useEffect(() => {
    if (bed) {
      refreshAlerts();
    }
  }, [bed, refreshAlerts]);

  const handleAssignPatient = async () => {
    if (!bed || !selectedPatientId) return;

    setLoading(true);
    setError(null);
    try {
      await assignPatient(bed.id, selectedPatientId);
      await refreshGrid();
      await refreshAlerts();
      setAssignDialogOpen(false);
      setSelectedPatientId('');
    } catch {
      setError('分配患者失败');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateAndAssign = async () => {
    if (!bed || !newPatient.name.trim()) return;

    setLoading(true);
    setError(null);
    try {
      const patient = await createPatient(newPatient);
      await assignPatient(bed.id, patient.id);
      await refreshGrid();
      await refreshAlerts();
      setCreateDialogOpen(false);
      setNewPatient({
        name: '',
        infection_status: 'none',
        immune_status: 'normal',
      });
    } catch {
      setError('创建并分配患者失败');
    } finally {
      setLoading(false);
    }
  };

  const handleRemovePatient = async () => {
    if (!bed || !bed.patient_id) return;

    setLoading(true);
    setError(null);
    try {
      await removePatient(bed.id);
      await refreshGrid();
      await refreshAlerts();
    } catch {
      setError('移除患者失败');
    } finally {
      setLoading(false);
    }
  };

  if (!bed) {
    return (
      <Card sx={{ height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
        <CardContent>
          <Typography color="text.secondary" align="center">
            请选择一个床位查看详情
          </Typography>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <CardHeader
        title={
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <HospitalIcon color="primary" />
            <Typography variant="h6">床位 {bed.id}</Typography>
          </Box>
        }
        action={
          onClose && (
            <IconButton onClick={onClose} size="small">
              <CloseIcon />
            </IconButton>
          )
        }
        sx={{ pb: 1 }}
      />
      <Divider />
      <CardContent sx={{ flex: 1, overflow: 'auto' }}>
        {error && (
          <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError(null)}>
            {error}
          </Alert>
        )}

        <Box sx={{ mb: 3 }}>
          <Typography variant="subtitle2" color="text.secondary" gutterBottom>
            基本信息
          </Typography>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
              <Typography variant="body2">位置：</Typography>
              <Typography variant="body2" sx={{ fontWeight: 'medium' }}>
                第 {bed.row + 1} 行，第 {bed.col + 1} 列
              </Typography>
            </Box>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <Typography variant="body2">状态：</Typography>
              <Chip
                label={STATUS_LABELS[bed.status] || bed.status}
                color={STATUS_COLORS[bed.status] || 'default'}
                size="small"
              />
            </Box>
            {bed.zone && (
              <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                <Typography variant="body2">区域：</Typography>
                <Typography variant="body2" sx={{ fontWeight: 'medium' }}>
                  {bed.zone}
                </Typography>
              </Box>
            )}
            {bed.notes && (
              <Box sx={{ mt: 1 }}>
                <Typography variant="body2" color="text.secondary">
                  备注：
                </Typography>
                <Typography variant="body2">{bed.notes}</Typography>
              </Box>
            )}
          </Box>
        </Box>

        <Divider sx={{ my: 2 }} />

        <Box sx={{ mb: 3 }}>
          <Typography variant="subtitle2" color="text.secondary" gutterBottom>
            患者信息
          </Typography>
          {bed.patient ? (
            <Box>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                <PersonIcon fontSize="small" color="primary" />
                <Typography variant="body1" sx={{ fontWeight: 'medium' }}>
                  {bed.patient.name}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  ({bed.patient.id})
                </Typography>
              </Box>
              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1, ml: 3 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <Typography variant="body2">感染状态：</Typography>
                  <Chip
                    label={INFECTION_LABELS[bed.patient.infection_status] || bed.patient.infection_status}
                    size="small"
                    color={bed.patient.infection_status === 'confirmed' ? 'error' : bed.patient.infection_status === 'suspected' ? 'warning' : 'default'}
                  />
                </Box>
                {bed.patient.infection_type && (
                  <Typography variant="body2" color="text.secondary">
                    感染类型：{bed.patient.infection_type}
                  </Typography>
                )}
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                  <Typography variant="body2">免疫状态：</Typography>
                  <Chip
                    label={IMMUNE_LABELS[bed.patient.immune_status] || bed.patient.immune_status}
                    size="small"
                    color={bed.patient.immune_status !== 'normal' ? 'warning' : 'success'}
                  />
                </Box>
              </Box>
              <Box sx={{ mt: 2 }}>
                <Button
                  variant="outlined"
                  color="error"
                  size="small"
                  startIcon={<DeleteIcon />}
                  onClick={handleRemovePatient}
                  disabled={loading}
                >
                  {loading ? <CircularProgress size={20} /> : '移除患者'}
                </Button>
              </Box>
            </Box>
          ) : (
            <Box>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                该床位暂无患者
              </Typography>
              <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap' }}>
                <Button
                  variant="contained"
                  size="small"
                  startIcon={<AddIcon />}
                  onClick={() => setAssignDialogOpen(true)}
                  disabled={loading || unassignedPatients.length === 0}
                >
                  分配患者
                </Button>
                <Button
                  variant="outlined"
                  size="small"
                  startIcon={<PersonIcon />}
                  onClick={() => setCreateDialogOpen(true)}
                  disabled={loading}
                >
                  新建患者
                </Button>
              </Box>
            </Box>
          )}
        </Box>

        <Divider sx={{ my: 2 }} />

        <Box>
          <Typography variant="subtitle2" color="text.secondary" gutterBottom>
            约束冲突 ({bedConflicts.length})
          </Typography>
          {bedConflicts.length > 0 ? (
            <List dense disablePadding>
              {bedConflicts.map((conflict) => (
                <ListItem
                  key={conflict.id}
                  sx={{
                    px: 1,
                    py: 1,
                    mb: 1,
                    bgcolor: 'action.hover',
                    borderRadius: 1,
                  }}
                >
                  <ListItemIcon sx={{ minWidth: 36 }}>
                    <WarningIcon color={SEVERITY_COLORS[conflict.severity]} />
                  </ListItemIcon>
                  <ListItemText
                    primary={
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        <Chip
                          label={SEVERITY_LABELS[conflict.severity]}
                          color={SEVERITY_COLORS[conflict.severity]}
                          size="small"
                        />
                        <Typography variant="body2" sx={{ fontWeight: 'medium' }}>
                          {conflict.rule_name}
                        </Typography>
                      </Box>
                    }
                    secondary={
                      <Typography variant="caption" color="text.secondary">
                        {conflict.description}
                      </Typography>
                    }
                  />
                </ListItem>
              ))}
            </List>
          ) : (
            <Box
              sx={{
                p: 2,
                bgcolor: 'success.lighter',
                borderRadius: 1,
                textAlign: 'center',
              }}
            >
              <Typography variant="body2" color="success.main">
                无约束冲突
              </Typography>
            </Box>
          )}
        </Box>
      </CardContent>

      <Dialog open={assignDialogOpen} onClose={() => setAssignDialogOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>分配患者到床位 {bed.id}</DialogTitle>
        <DialogContent>
          <FormControl fullWidth sx={{ mt: 1 }}>
            <InputLabel>选择患者</InputLabel>
            <Select
              value={selectedPatientId}
              onChange={(e) => setSelectedPatientId(e.target.value)}
              label="选择患者"
            >
              {unassignedPatients.map((patient) => (
                <MenuItem key={patient.id} value={patient.id}>
                  {patient.name} ({patient.id})
                  {patient.infection_status !== 'none' && ` - ${INFECTION_LABELS[patient.infection_status]}`}
                  {patient.immune_status !== 'normal' && ` - ${IMMUNE_LABELS[patient.immune_status]}`}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          {unassignedPatients.length === 0 && (
            <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
              暂无未分配的患者，请先创建新患者
            </Typography>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setAssignDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleAssignPatient}
            variant="contained"
            disabled={!selectedPatientId || loading}
          >
            {loading ? <CircularProgress size={20} /> : '确认分配'}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={createDialogOpen} onClose={() => setCreateDialogOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>创建新患者并分配到床位 {bed.id}</DialogTitle>
        <DialogContent>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, mt: 1 }}>
            <TextField
              label="患者姓名"
              value={newPatient.name}
              onChange={(e) => setNewPatient({ ...newPatient, name: e.target.value })}
              fullWidth
              required
            />
            <FormControl fullWidth>
              <InputLabel>感染状态</InputLabel>
              <Select
                value={newPatient.infection_status}
                onChange={(e) => setNewPatient({ ...newPatient, infection_status: e.target.value as 'none' | 'suspected' | 'confirmed' | 'colonized' | 'cleared' })}
                label="感染状态"
              >
                <MenuItem value="none">无感染</MenuItem>
                <MenuItem value="suspected">疑似感染</MenuItem>
                <MenuItem value="confirmed">确诊感染</MenuItem>
                <MenuItem value="colonized">定植</MenuItem>
                <MenuItem value="cleared">已清除</MenuItem>
              </Select>
            </FormControl>
            <FormControl fullWidth>
              <InputLabel>免疫状态</InputLabel>
              <Select
                value={newPatient.immune_status}
                onChange={(e) => setNewPatient({ ...newPatient, immune_status: e.target.value as 'normal' | 'suppressed' | 'compromised' })}
                label="免疫状态"
              >
                <MenuItem value="normal">免疫功能正常</MenuItem>
                <MenuItem value="suppressed">免疫抑制</MenuItem>
                <MenuItem value="compromised">免疫缺陷</MenuItem>
              </Select>
            </FormControl>
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCreateDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleCreateAndAssign}
            variant="contained"
            disabled={!newPatient.name.trim() || loading}
          >
            {loading ? <CircularProgress size={20} /> : '创建并分配'}
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
};

BedDetailPanel.displayName = 'BedDetailPanel';

export default memo(BedDetailPanel);

import React, { useState, useMemo, memo } from 'react';
import {
  Box,
  Card,
  CardContent,
  CardHeader,
  Typography,
  Chip,
  Button,
  Divider,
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
  InputAdornment,
  Tooltip,
  IconButton,
  List,
} from '@mui/material';
import {
  Person as PersonIcon,
  Add as AddIcon,
  Search as SearchIcon,
  Clear as ClearIcon,
} from '@mui/icons-material';
import { usePatients } from '../context/PatientContext';
import { useGrid } from '../context/GridContext';
import DraggablePatient from './DraggablePatient';
import type { Patient, CreatePatientRequest, UpdatePatientRequest } from '../api/patients';

interface PatientPanelProps {
  compact?: boolean;
}

const PatientPanel: React.FC<PatientPanelProps> = ({ compact = false }) => {
  const {
    patients,
    statistics,
    loading,
    error,
    createPatient,
    updatePatient,
    deletePatient,
    searchPatients,
  } = usePatients();
  const { getBedById } = useGrid();

  const [searchQuery, setSearchQuery] = useState('');
  const [infectionFilter, setInfectionFilter] = useState<string>('all');
  const [immuneFilter, setImmuneFilter] = useState<string>('all');
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [editDialogOpen, setEditDialogOpen] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(null);
  const [actionLoading, setActionLoading] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);

  const [newPatient, setNewPatient] = useState<CreatePatientRequest>({
    name: '',
    infection_status: 'none',
    immune_status: 'normal',
    infection_types: [],
  });

  const [editPatient, setEditPatient] = useState<UpdatePatientRequest>({});

  const filteredPatients = useMemo(() => {
    let result = searchQuery ? searchPatients(searchQuery) : patients;

    if (infectionFilter !== 'all') {
      result = result.filter(p => p.infection_status === infectionFilter);
    }

    if (immuneFilter !== 'all') {
      result = result.filter(p => p.immune_status === immuneFilter);
    }

    return result;
  }, [patients, searchQuery, infectionFilter, immuneFilter, searchPatients]);

  const handleCreatePatient = async () => {
    if (!newPatient.name.trim()) return;

    setActionLoading(true);
    setActionError(null);
    try {
      await createPatient(newPatient);
      setCreateDialogOpen(false);
      setNewPatient({
        name: '',
        infection_status: 'none',
        immune_status: 'normal',
        infection_types: [],
      });
    } catch {
      setActionError('创建患者失败');
    } finally {
      setActionLoading(false);
    }
  };

  const handleUpdatePatient = async () => {
    if (!selectedPatient) return;

    setActionLoading(true);
    setActionError(null);
    try {
      await updatePatient(selectedPatient.id, editPatient);
      setEditDialogOpen(false);
      setSelectedPatient(null);
      setEditPatient({});
    } catch {
      setActionError('更新患者信息失败');
    } finally {
      setActionLoading(false);
    }
  };

  const handleDeletePatient = async () => {
    if (!selectedPatient) return;

    setActionLoading(true);
    setActionError(null);
    try {
      await deletePatient(selectedPatient.id);
      setDeleteDialogOpen(false);
      setSelectedPatient(null);
    } catch {
      setActionError('删除患者失败');
    } finally {
      setActionLoading(false);
    }
  };

  const openEditDialog = (patient: Patient) => {
    setSelectedPatient(patient);
    setEditPatient({
      name: patient.name,
      infection_status: patient.infection_status,
      immune_status: patient.immune_status,
      infection_types: patient.infection_types,
    });
    setEditDialogOpen(true);
  };

  const openDeleteDialog = (patient: Patient) => {
    setSelectedPatient(patient);
    setDeleteDialogOpen(true);
  };

  const clearFilters = () => {
    setSearchQuery('');
    setInfectionFilter('all');
    setImmuneFilter('all');
  };

  const hasActiveFilters = searchQuery || infectionFilter !== 'all' || immuneFilter !== 'all';

  const getPatientBedInfo = (patient: Patient): string => {
    if (!patient.bed_id) return '未分配床位';
    const bed = getBedById(patient.bed_id);
    return bed ? `床位 ${bed.id}` : `床位 ${patient.bed_id}`;
  };

  return (
    <Card sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <CardHeader
        title={
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <PersonIcon color="primary" />
            <Typography variant="h6">患者管理</Typography>
            <Chip label={statistics.totalPatients} size="small" color="primary" />
          </Box>
        }
        action={
          <Button
            variant="contained"
            size="small"
            startIcon={<AddIcon />}
            onClick={() => setCreateDialogOpen(true)}
          >
            新建患者
          </Button>
        }
        sx={{ pb: 1 }}
      />
      <Divider />

      <Box sx={{ p: 2, bgcolor: 'action.hover' }}>
        <Box sx={{ display: 'flex', gap: 1, mb: 1 }}>
          <TextField
            size="small"
            placeholder="搜索患者..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            slotProps={{
              input: {
                startAdornment: (
                  <InputAdornment position="start">
                    <SearchIcon fontSize="small" />
                  </InputAdornment>
                ),
              },
            }}
            sx={{ flex: 1 }}
          />
          {hasActiveFilters && (
            <Tooltip title="清除筛选">
              <IconButton size="small" onClick={clearFilters}>
                <ClearIcon />
              </IconButton>
            </Tooltip>
          )}
        </Box>

        {!compact && (
          <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap' }}>
            <FormControl size="small" sx={{ minWidth: 120 }}>
              <InputLabel>感染状态</InputLabel>
              <Select
                value={infectionFilter}
                onChange={(e) => setInfectionFilter(e.target.value)}
                label="感染状态"
              >
                <MenuItem value="all">全部</MenuItem>
                <MenuItem value="none">无感染</MenuItem>
                <MenuItem value="suspected">疑似感染</MenuItem>
                <MenuItem value="confirmed">确诊感染</MenuItem>
                <MenuItem value="colonized">定植</MenuItem>
                <MenuItem value="cleared">已清除</MenuItem>
              </Select>
            </FormControl>
            <FormControl size="small" sx={{ minWidth: 120 }}>
              <InputLabel>免疫状态</InputLabel>
              <Select
                value={immuneFilter}
                onChange={(e) => setImmuneFilter(e.target.value)}
                label="免疫状态"
              >
                <MenuItem value="all">全部</MenuItem>
                <MenuItem value="normal">正常</MenuItem>
                <MenuItem value="suppressed">免疫抑制</MenuItem>
                <MenuItem value="compromised">免疫缺陷</MenuItem>
              </Select>
            </FormControl>
          </Box>
        )}

        <Alert severity="info" sx={{ mt: 1, py: 0.5 }}>
          <Typography variant="caption">
            未分配床位的患者可拖拽到网格空床位
          </Typography>
        </Alert>
      </Box>

      <Divider />

      <CardContent sx={{ flex: 1, overflow: 'auto', p: 0 }}>
        {error && (
          <Alert severity="error" sx={{ m: 2 }} onClose={() => {}}>
            {error}
          </Alert>
        )}

        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', p: 4 }}>
            <CircularProgress />
          </Box>
        ) : filteredPatients.length === 0 ? (
          <Box sx={{ p: 4, textAlign: 'center' }}>
            <Typography color="text.secondary">
              {hasActiveFilters ? '没有找到匹配的患者' : '暂无患者数据'}
            </Typography>
          </Box>
        ) : (
          <List disablePadding>
            {filteredPatients.map((patient) => (
              <DraggablePatient
                key={patient.id}
                patient={patient}
                bedInfo={getPatientBedInfo(patient)}
                onEdit={openEditDialog}
                onDelete={openDeleteDialog}
              />
            ))}
          </List>
        )}
      </CardContent>

      <Divider />
      <Box sx={{ p: 1.5, bgcolor: 'action.hover' }}>
        <Box sx={{ display: 'flex', justifyContent: 'space-around', textAlign: 'center' }}>
          <Box>
            <Typography variant="caption" color="text.secondary">感染患者</Typography>
            <Typography variant="body2" sx={{ fontWeight: 'bold' }} color="error.main">
              {statistics.infectedPatients}
            </Typography>
          </Box>
          <Box>
            <Typography variant="caption" color="text.secondary">免疫抑制</Typography>
            <Typography variant="body2" sx={{ fontWeight: 'bold' }} color="warning.main">
              {statistics.immuneSuppressedPatients}
            </Typography>
          </Box>
          <Box>
            <Typography variant="caption" color="text.secondary">未分配</Typography>
            <Typography variant="body2" sx={{ fontWeight: 'bold' }} color="info.main">
              {statistics.unassignedPatients}
            </Typography>
          </Box>
        </Box>
      </Box>

      <Dialog open={createDialogOpen} onClose={() => setCreateDialogOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>创建新患者</DialogTitle>
        <DialogContent>
          {actionError && (
            <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
              {actionError}
            </Alert>
          )}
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
            onClick={handleCreatePatient}
            variant="contained"
            disabled={!newPatient.name.trim() || actionLoading}
          >
            {actionLoading ? <CircularProgress size={20} /> : '创建'}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={editDialogOpen} onClose={() => setEditDialogOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>编辑患者信息</DialogTitle>
        <DialogContent>
          {actionError && (
            <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError(null)}>
              {actionError}
            </Alert>
          )}
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, mt: 1 }}>
            <TextField
              label="患者姓名"
              value={editPatient.name || ''}
              onChange={(e) => setEditPatient({ ...editPatient, name: e.target.value })}
              fullWidth
            />
            <FormControl fullWidth>
              <InputLabel>感染状态</InputLabel>
              <Select
                value={editPatient.infection_status || 'none'}
                onChange={(e) => setEditPatient({ ...editPatient, infection_status: e.target.value as 'none' | 'suspected' | 'confirmed' | 'colonized' | 'cleared' })}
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
                value={editPatient.immune_status || 'normal'}
                onChange={(e) => setEditPatient({ ...editPatient, immune_status: e.target.value as 'normal' | 'suppressed' | 'compromised' })}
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
          <Button onClick={() => setEditDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleUpdatePatient}
            variant="contained"
            disabled={actionLoading}
          >
            {actionLoading ? <CircularProgress size={20} /> : '保存'}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={deleteDialogOpen} onClose={() => setDeleteDialogOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>确认删除</DialogTitle>
        <DialogContent>
          <Typography>
            确定要删除患者 <strong>{selectedPatient?.name}</strong> ({selectedPatient?.id}) 吗？
          </Typography>
          {selectedPatient?.bed_id && (
            <Alert severity="warning" sx={{ mt: 2 }}>
              该患者已分配到床位 {selectedPatient.bed_id}，删除后将自动解除床位关联。
            </Alert>
          )}
          {actionError && (
            <Alert severity="error" sx={{ mt: 2 }} onClose={() => setActionError(null)}>
              {actionError}
            </Alert>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteDialogOpen(false)}>取消</Button>
          <Button
            onClick={handleDeletePatient}
            variant="contained"
            color="error"
            disabled={actionLoading}
          >
            {actionLoading ? <CircularProgress size={20} /> : '删除'}
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
};

PatientPanel.displayName = 'PatientPanel';

export default memo(PatientPanel);

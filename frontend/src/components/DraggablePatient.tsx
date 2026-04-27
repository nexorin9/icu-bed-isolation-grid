import React, { useRef, useEffect } from 'react';
import { useDrag } from 'react-dnd';
import {
  ListItem,
  ListItemIcon,
  ListItemText,
  Avatar,
  Typography,
  Box,
  Chip,
  IconButton,
  Tooltip,
} from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import DeleteIcon from '@mui/icons-material/Delete';
import DragIndicatorIcon from '@mui/icons-material/DragIndicator';
import type { Patient } from '../api/patients';

const DRAGGABLE_PATIENT = 'DRAGGABLE_PATIENT';

const INFECTION_LABELS: Record<string, string> = {
  none: '无感染',
  suspected: '疑似感染',
  confirmed: '确诊感染',
  cleared: '已清除',
  colonized: '定植',
};

const INFECTION_COLORS: Record<string, 'success' | 'warning' | 'error' | 'default' | 'info'> = {
  none: 'success',
  suspected: 'warning',
  confirmed: 'error',
  cleared: 'info',
  colonized: 'default',
};

const IMMUNE_LABELS: Record<string, string> = {
  normal: '免疫功能正常',
  suppressed: '免疫抑制',
  compromised: '免疫缺陷',
};

const IMMUNE_COLORS: Record<string, 'success' | 'warning' | 'error'> = {
  normal: 'success',
  suppressed: 'warning',
  compromised: 'error',
};

interface DraggablePatientProps {
  patient: Patient;
  bedInfo: string;
  onEdit: (patient: Patient) => void;
  onDelete: (patient: Patient) => void;
  isDragging?: boolean;
}

const DraggablePatient: React.FC<DraggablePatientProps> = ({
  patient,
  bedInfo,
  onEdit,
  onDelete,
}) => {
  const ref = useRef<HTMLLIElement>(null);

  const [{ isDragging }, drag] = useDrag({
    type: DRAGGABLE_PATIENT,
    item: { patient },
    canDrag: !patient.bed_id,
    collect: (monitor) => ({
      isDragging: monitor.isDragging(),
    }),
  });

  const getPatientInitial = (name: string): string => {
    return name.charAt(0).toUpperCase();
  };

  const isUnassigned = !patient.bed_id;

  // 在 effect 中调用 drag，避免在渲染期间访问 ref
  useEffect(() => {
    if (ref.current) {
      drag(ref);
    }
  }, [drag]);

  return (
    <ListItem
      ref={ref}
      sx={{
        px: 2,
        py: 1.5,
        borderBottom: '1px solid',
        borderColor: 'divider',
        bgcolor: isDragging ? 'action.selected' : 'inherit',
        opacity: isDragging ? 0.5 : 1,
        cursor: isUnassigned ? 'grab' : 'default',
        '&:hover': {
          bgcolor: isDragging ? 'action.selected' : 'action.hover',
        },
        transition: 'opacity 0.2s, background-color 0.2s',
      }}
      secondaryAction={
        <Box>
          <Tooltip title="编辑">
            <IconButton size="small" onClick={() => onEdit(patient)}>
              <EditIcon fontSize="small" />
            </IconButton>
          </Tooltip>
          <Tooltip title="删除">
            <IconButton size="small" color="error" onClick={() => onDelete(patient)}>
              <DeleteIcon fontSize="small" />
            </IconButton>
          </Tooltip>
        </Box>
      }
    >
      <ListItemIcon>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          {isUnassigned && (
            <DragIndicatorIcon
              fontSize="small"
              color="action"
              sx={{ cursor: 'grab' }}
            />
          )}
          <Avatar
            sx={{
              width: 36,
              height: 36,
              bgcolor: patient.infection_status !== 'none' ? 'error.light' : 'primary.light',
            }}
          >
            {getPatientInitial(patient.name)}
          </Avatar>
        </Box>
      </ListItemIcon>
      <ListItemText
        primary={
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <Typography variant="body1" sx={{ fontWeight: 'medium' }}>
              {patient.name}
            </Typography>
            <Typography variant="caption" color="text.secondary">
              {patient.id}
            </Typography>
            {isUnassigned && (
              <Chip
                label="可拖拽"
                size="small"
                color="primary"
                variant="outlined"
                sx={{ height: 18, fontSize: '0.65rem' }}
              />
            )}
          </Box>
        }
        secondary={
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5, mt: 0.5, flexWrap: 'wrap' }}>
            <Chip
              label={INFECTION_LABELS[patient.infection_status]}
              size="small"
              color={INFECTION_COLORS[patient.infection_status]}
              sx={{ height: 20, fontSize: '0.7rem' }}
            />
            {patient.immune_status !== 'normal' && (
              <Chip
                label={IMMUNE_LABELS[patient.immune_status]}
                size="small"
                color={IMMUNE_COLORS[patient.immune_status]}
                sx={{ height: 20, fontSize: '0.7rem' }}
              />
            )}
            <Typography variant="caption" color="text.secondary" sx={{ ml: 1 }}>
              {bedInfo}
            </Typography>
          </Box>
        }
      />
    </ListItem>
  );
};

export default DraggablePatient;

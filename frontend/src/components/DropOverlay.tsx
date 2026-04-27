import React, { useMemo } from 'react';
import { useDrop } from 'react-dnd';
import { Box, Snackbar, Alert, Typography } from '@mui/material';
import { useGrid } from '../context/GridContext';
import { useAlerts } from '../context/AlertContext';
import { conflictsApi } from '../api/conflicts';
import type { Bed } from '../api/beds';
import type { Patient } from '../api/patients';
import type { Conflict } from '../api/conflicts';

const DRAGGABLE_PATIENT = 'DRAGGABLE_PATIENT';

interface DropOverlayProps {
  cellSize: number;
  scale: number;
  offset: { x: number; y: number };
  onPatientDropped?: (patient: Patient, bed: Bed) => void;
}

const DropOverlay: React.FC<DropOverlayProps> = ({
  cellSize,
  scale,
  offset,
  onPatientDropped,
}) => {
  const { beds, assignPatient } = useGrid();
  const { refreshConflicts } = useAlerts();

  const actualCellSize = cellSize * scale;

  const [warningOpen, setWarningOpen] = React.useState(false);
  const [warningMessage, setWarningMessage] = React.useState('');

  const emptyBeds = useMemo(() => beds.filter(b => b.status === 'empty' && !b.patient), [beds]);

  const checkConflicts = async (patient: Patient, targetBedId: string): Promise<Conflict[]> => {
    try {
      const response = await conflictsApi.checkAssignment(patient.id, targetBedId);
      return response.conflicts || [];
    } catch (error) {
      console.error('Failed to check conflicts:', error);
      return [];
    }
  };

  const handleDrop = async (patient: Patient, bed: Bed) => {
    try {
      const conflicts = await checkConflicts(patient, bed.id);

      if (conflicts.length > 0) {
        const highSeverity = conflicts.filter(c => c.severity === 'high');
        if (highSeverity.length > 0) {
          const messages = highSeverity.map(c => c.description).join('\n');
          setWarningMessage(`警告：存在高风险冲突！\n${messages}`);
          setWarningOpen(true);
        }
      }

      await assignPatient(bed.id, patient.id);
      await refreshConflicts();
      onPatientDropped?.(patient, bed);
    } catch (error) {
      console.error('Failed to assign patient:', error);
      setWarningMessage('分配患者失败，请重试');
      setWarningOpen(true);
    }
  };

  return (
    <Box
      sx={{
        position: 'absolute',
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        pointerEvents: 'none',
      }}
    >
      {emptyBeds.map((bed) => (
        <DropZone
          key={bed.id}
          bed={bed}
          x={offset.x + bed.col * actualCellSize}
          y={offset.y + bed.row * actualCellSize}
          size={actualCellSize}
          onDrop={handleDrop}
        />
      ))}

      <Snackbar
        open={warningOpen}
        autoHideDuration={5000}
        onClose={() => setWarningOpen(false)}
        anchorOrigin={{ vertical: 'top', horizontal: 'center' }}
      >
        <Alert
          onClose={() => setWarningOpen(false)}
          severity="warning"
          sx={{ width: '100%' }}
        >
          <Typography variant="body2" sx={{ whiteSpace: 'pre-line' }}>
            {warningMessage}
          </Typography>
        </Alert>
      </Snackbar>
    </Box>
  );
};

interface DropZoneProps {
  bed: Bed;
  x: number;
  y: number;
  size: number;
  onDrop: (patient: Patient, bed: Bed) => void;
}

const DropZone: React.FC<DropZoneProps> = ({ bed, x, y, size, onDrop }) => {
  const [{ isOver, canDrop }, drop] = useDrop({
    accept: DRAGGABLE_PATIENT,
    drop: (item: { patient: Patient }) => {
      onDrop(item.patient, bed);
    },
    collect: (monitor) => ({
      isOver: monitor.isOver(),
      canDrop: monitor.canDrop(),
    }),
  });

  const showIndicator = canDrop && isOver;

  return (
    <Box
      ref={drop as unknown as React.Ref<HTMLDivElement>}
      sx={{
        position: 'absolute',
        left: x,
        top: y,
        width: size,
        height: size,
        pointerEvents: 'auto',
        cursor: canDrop ? 'copy' : 'default',
        ...(showIndicator && {
          bgcolor: 'rgba(25, 118, 210, 0.2)',
          border: '3px dashed #1976d2',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }),
      }}
    >
      {showIndicator && (
        <Typography
          variant="caption"
          sx={{
            bgcolor: 'primary.main',
            color: 'white',
            px: 1,
            py: 0.5,
            borderRadius: 1,
            fontWeight: 'bold',
          }}
        >
          放置
        </Typography>
      )}
    </Box>
  );
};

export default DropOverlay;

import React, { useState, useRef } from 'react';
import {
  Box,
  Button,
  Menu,
  MenuItem,
  ListItemIcon,
  ListItemText,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Typography,
  CircularProgress,
  Alert,
} from '@mui/material';
import {
  Download as DownloadIcon,
  Description as JsonIcon,
  TableChart as CsvIcon,
  PictureAsPdf as PdfIcon,
} from '@mui/icons-material';
import { exportData as doExport, type ExportData, type ExportFormat } from '../utils/export';
import { bedsApi, patientsApi, conflictsApi } from '../api';

interface ExportButtonProps {
  gridConfig?: {
    rows: number;
    cols: number;
  };
  variant?: 'button' | 'icon';
  size?: 'small' | 'medium' | 'large';
}

export const ExportButton: React.FC<ExportButtonProps> = ({
  gridConfig,
  variant = 'button',
  size = 'medium',
}) => {
  const [menuOpen, setMenuOpen] = useState(false);
  const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);

  const handleMenuOpen = () => {
    setAnchorEl(buttonRef.current);
    setMenuOpen(true);
  };
  const handleMenuClose = () => setMenuOpen(false);

  const handleExport = async (format: ExportFormat) => {
    handleMenuClose();
    setDialogOpen(true);
    setExporting(true);
    setError(null);
    setSuccess(null);

    try {
      const beds = await bedsApi.getAll();
      const patients = await patientsApi.getAll();
      const conflicts = await conflictsApi.getAll();

      const data: ExportData = {
        beds,
        patients,
        conflicts,
        exportedAt: new Date().toISOString(),
        gridConfig,
      };

      doExport(data, format);
      setSuccess(`数据已成功导出为 ${format.toUpperCase()} 格式`);
    } catch (err) {
      setError(`导出失败: ${err instanceof Error ? err.message : '未知错误'}`);
    } finally {
      setExporting(false);
    }
  };

  const handleDialogClose = () => {
    setDialogOpen(false);
    setError(null);
    setSuccess(null);
  };

  return (
    <Box>
      <Button
        ref={buttonRef}
        variant={variant === 'icon' ? 'outlined' : 'contained'}
        size={size}
        startIcon={variant === 'icon' ? <DownloadIcon /> : <DownloadIcon />}
        onClick={handleMenuOpen}
        color="primary"
      >
        {variant === 'button' ? '导出数据' : ''}
      </Button>

      <Menu
        anchorEl={anchorEl}
        open={menuOpen}
        onClose={handleMenuClose}
        anchorOrigin={{
          vertical: 'bottom',
          horizontal: 'left',
        }}
      >
        <MenuItem onClick={() => handleExport('json')}>
          <ListItemIcon>
            <JsonIcon fontSize="small" />
          </ListItemIcon>
          <ListItemText primary="导出为 JSON" />
        </MenuItem>
        <MenuItem onClick={() => handleExport('csv')}>
          <ListItemIcon>
            <CsvIcon fontSize="small" />
          </ListItemIcon>
          <ListItemText primary="导出为 CSV" />
        </MenuItem>
        <MenuItem onClick={() => handleExport('pdf')}>
          <ListItemIcon>
            <PdfIcon fontSize="small" />
          </ListItemIcon>
          <ListItemText primary="导出为 PDF 报告" />
        </MenuItem>
      </Menu>

      <Dialog open={dialogOpen} onClose={handleDialogClose} maxWidth="sm">
        <DialogTitle>数据导出</DialogTitle>
        <DialogContent>
          {exporting && (
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, py: 2 }}>
              <CircularProgress size={24} />
              <Typography>正在导出数据...</Typography>
            </Box>
          )}
          {error && (
            <Alert severity="error" sx={{ mt: 2 }}>
              {error}
            </Alert>
          )}
          {success && (
            <Alert severity="success" sx={{ mt: 2 }}>
              {success}
            </Alert>
          )}
          {!exporting && !error && !success && (
            <Typography color="text.secondary">
              请选择导出格式...
            </Typography>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={handleDialogClose} color="primary">
            关闭
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
};

export default ExportButton;
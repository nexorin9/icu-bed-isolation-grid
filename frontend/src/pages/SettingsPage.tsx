import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Box,
  Card,
  CardContent,
  Typography,
  Switch,
  FormControlLabel,
  Divider,
  TextField,
  Button,
  Alert,
  Slider,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  RadioGroup,
  Radio,
  FormControlLabel as MuiFormControlLabel,
  Collapse,
  IconButton,
} from '@mui/material';
import SaveIcon from '@mui/icons-material/Save';
import RestartAltIcon from '@mui/icons-material/RestartAlt';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import ExpandLessIcon from '@mui/icons-material/ExpandLess';
import HistoryIcon from '@mui/icons-material/History';
import BackupIcon from '@mui/icons-material/Backup';
import { useThemeContext, type ThemeMode } from '../theme';
import { useLanguage } from '../context/LanguageContext';
import AuditLogPanel from '../components/AuditLogPanel';
import BackupPanel from '../components/BackupPanel';

function SettingsPage() {
  const { t } = useTranslation();
  const { mode, setMode } = useThemeContext();
  const { language, setLanguage } = useLanguage();
  const [soundEnabled, setSoundEnabled] = useState(true);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [refreshInterval, setRefreshInterval] = useState(5);
  const [gridRows, setGridRows] = useState(6);
  const [gridCols, setGridCols] = useState(8);
  const [saved, setSaved] = useState(false);
  const [showAuditLogs, setShowAuditLogs] = useState(false);
  const [showBackup, setShowBackup] = useState(false);

  const handleSave = () => {
    const settings = {
      soundEnabled,
      autoRefresh,
      refreshInterval,
      language,
      gridRows,
      gridCols,
      themeMode: mode,
    };
    localStorage.setItem('icu-bed-settings', JSON.stringify(settings));
    setSaved(true);
    setTimeout(() => setSaved(false), 3000);
  };

  const handleReset = () => {
    setSoundEnabled(true);
    setAutoRefresh(true);
    setRefreshInterval(5);
    setLanguage('zh');
    setGridRows(6);
    setGridCols(8);
    setMode('light');
    localStorage.removeItem('icu-bed-settings');
  };

  const handleThemeChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setMode(event.target.value as ThemeMode);
  };

  const handleLanguageChange = (newLang: string) => {
    setLanguage(newLang);
  };

  return (
    <Box sx={{ p: 2 }}>
      {saved && (
        <Alert severity="success" sx={{ mb: 2 }}>
          {t('settings.saved')}
        </Alert>
      )}

      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            {t('settings.theme.title')}
          </Typography>
          <FormControl component="fieldset">
            <RadioGroup
              value={mode}
              onChange={handleThemeChange}
              row
            >
              <MuiFormControlLabel
                value="light"
                control={<Radio />}
                label={t('settings.theme.light')}
              />
              <MuiFormControlLabel
                value="dark"
                control={<Radio />}
                label={t('settings.theme.dark')}
              />
            </RadioGroup>
          </FormControl>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
            {mode === 'light' ? t('settings.theme.lightDescription') : t('settings.theme.darkDescription')}
          </Typography>
        </CardContent>
      </Card>

      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            {t('settings.notification.title')}
          </Typography>
          <FormControlLabel
            control={
              <Switch
                checked={soundEnabled}
                onChange={(e) => setSoundEnabled(e.target.checked)}
              />
            }
            label={t('settings.notification.soundEnabled')}
          />
          <Box sx={{ mt: 2 }}>
            <FormControlLabel
              control={
                <Switch
                  checked={autoRefresh}
                  onChange={(e) => setAutoRefresh(e.target.checked)}
                />
              }
              label={t('settings.notification.autoRefresh')}
            />
          </Box>
          {autoRefresh && (
            <Box sx={{ mt: 2, px: 1 }}>
              <Typography gutterBottom>
                {t('settings.notification.refreshInterval', { seconds: refreshInterval })}
              </Typography>
              <Slider
                value={refreshInterval}
                onChange={(_, value) => setRefreshInterval(value as number)}
                min={1}
                max={30}
                step={1}
                marks={[
                  { value: 1, label: '1s' },
                  { value: 10, label: '10s' },
                  { value: 20, label: '20s' },
                  { value: 30, label: '30s' },
                ]}
              />
            </Box>
          )}
        </CardContent>
      </Card>

      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            {t('settings.display.title')}
          </Typography>
          <FormControl fullWidth sx={{ mb: 2 }}>
            <InputLabel>{t('settings.display.language')}</InputLabel>
            <Select
              value={language}
              label={t('settings.display.language')}
              onChange={(e) => handleLanguageChange(e.target.value)}
            >
              <MenuItem value="zh">{t('settings.display.chinese')}</MenuItem>
              <MenuItem value="en">{t('settings.display.english')}</MenuItem>
            </Select>
          </FormControl>
        </CardContent>
      </Card>

      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            {t('settings.grid.title')}
          </Typography>
          <Box sx={{ display: 'flex', gap: 2, mb: 2 }}>
            <TextField
              type="number"
              label={t('settings.grid.rows')}
              value={gridRows}
              onChange={(e) => setGridRows(parseInt(e.target.value) || 6)}
              slotProps={{ htmlInput: { min: 1, max: 26 } }}
              sx={{ width: 100 }}
            />
            <TextField
              type="number"
              label={t('settings.grid.cols')}
              value={gridCols}
              onChange={(e) => setGridCols(parseInt(e.target.value) || 8)}
              slotProps={{ htmlInput: { min: 1, max: 99 } }}
              sx={{ width: 100 }}
            />
          </Box>
          <Typography variant="body2" color="text.secondary">
            {t('settings.grid.currentGrid', { rows: gridRows, cols: gridCols, total: gridRows * gridCols })}
          </Typography>
        </CardContent>
      </Card>

      <Divider sx={{ my: 2 }} />

      {/* 数据备份 */}
      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Box
            sx={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              cursor: 'pointer',
            }}
            onClick={() => setShowBackup(!showBackup)}
          >
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
              <BackupIcon />
              <Typography variant="h6">
                数据备份与恢复
              </Typography>
            </Box>
            <IconButton size="small">
              {showBackup ? <ExpandLessIcon /> : <ExpandMoreIcon />}
            </IconButton>
          </Box>
          <Collapse in={showBackup}>
            <Box sx={{ mt: 2 }}>
              <BackupPanel />
            </Box>
          </Collapse>
        </CardContent>
      </Card>

      <Divider sx={{ my: 2 }} />

      {/* 操作日志 */}
      <Card sx={{ mb: 2 }}>
        <CardContent>
          <Box
            sx={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              cursor: 'pointer',
            }}
            onClick={() => setShowAuditLogs(!showAuditLogs)}
          >
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
              <HistoryIcon />
              <Typography variant="h6">
                {t('settings.auditLog.title')}
              </Typography>
            </Box>
            <IconButton size="small">
              {showAuditLogs ? <ExpandLessIcon /> : <ExpandMoreIcon />}
            </IconButton>
          </Box>
          <Collapse in={showAuditLogs}>
            <Box sx={{ mt: 2 }}>
              <AuditLogPanel />
            </Box>
          </Collapse>
        </CardContent>
      </Card>

      <Divider sx={{ my: 2 }} />

      <Box sx={{ display: 'flex', gap: 2 }}>
        <Button
          variant="contained"
          startIcon={<SaveIcon />}
          onClick={handleSave}
        >
          {t('settings.actions.save')}
        </Button>
        <Button
          variant="outlined"
          startIcon={<RestartAltIcon />}
          onClick={handleReset}
        >
          {t('settings.actions.reset')}
        </Button>
      </Box>
    </Box>
  );
}

export default SettingsPage;

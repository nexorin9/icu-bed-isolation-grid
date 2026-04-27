import React, { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Paper,
  Typography,
  IconButton,
  Badge,
  Slide,
  List,
  ListItem,
  ListItemText,
  ListItemIcon,
  Button,
  Chip,
  Collapse,
  Divider,
  Tooltip,
  Snackbar,
  Alert as MuiAlert,
} from '@mui/material';
import {
  Notifications as NotificationsIcon,
  Warning as WarningIcon,
  Error as ErrorIcon,
  Info as InfoIcon,
  Close as CloseIcon,
  ExpandMore as ExpandMoreIcon,
  ExpandLess as ExpandLessIcon,
  CheckCircle as CheckCircleIcon,
  Cancel as CancelIcon,
  Delete as DeleteIcon,
} from '@mui/icons-material';
import { useAlerts } from '../context/AlertContext';
import type { Alert } from '../api/conflicts';

interface AlertNotificationProps {
  showSnackbar?: boolean;
  maxVisible?: number;
}

const getSeverityConfig = (severity: 'high' | 'medium' | 'low') => {
  switch (severity) {
    case 'high':
      return {
        color: '#d32f2f',
        bgColor: '#ffebee',
        icon: <ErrorIcon sx={{ color: '#d32f2f' }} />,
        label: '高风险',
        borderColor: '#ef5350',
      };
    case 'medium':
      return {
        color: '#ed6c02',
        bgColor: '#fff3e0',
        icon: <WarningIcon sx={{ color: '#ed6c02' }} />,
        label: '中风险',
        borderColor: '#ff9800',
      };
    case 'low':
      return {
        color: '#0288d1',
        bgColor: '#e1f5fe',
        icon: <InfoIcon sx={{ color: '#0288d1' }} />,
        label: '低风险',
        borderColor: '#29b6f6',
      };
  }
};

const AlertNotification: React.FC<AlertNotificationProps> = ({
  showSnackbar = true,
  maxVisible = 5,
}) => {
  const {
    alerts,
    alertStatistics,
    hasHighRisk,
    acknowledgeAlert,
    ignoreAlert,
    resolveAlert,
    refreshAlerts,
  } = useAlerts();

  const [expanded, setExpanded] = useState(false);
  const [latestAlert, setLatestAlert] = useState<Alert | null>(null);
  const [snackbarOpen, setSnackbarOpen] = useState(false);
  const [processingId, setProcessingId] = useState<string | null>(null);

  // Play sound for high-risk alerts
  const playAlertSound = useCallback(() => {
    try {
      const audioContext = new (window.AudioContext || (window as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext)();
      const oscillator = audioContext.createOscillator();
      const gainNode = audioContext.createGain();

      oscillator.connect(gainNode);
      gainNode.connect(audioContext.destination);

      oscillator.frequency.value = 800;
      oscillator.type = 'sine';
      gainNode.gain.value = 0.3;

      oscillator.start();
      gainNode.gain.exponentialRampToValueAtTime(0.01, audioContext.currentTime + 0.3);
      oscillator.stop(audioContext.currentTime + 0.3);
    } catch {
      // Audio not supported or blocked
    }
  }, []);

  // Show snackbar for new high-risk alerts
  useEffect(() => {
    if (showSnackbar && hasHighRisk && alerts.length > 0) {
      const unacknowledgedHighAlerts = alerts.filter(
        (a) => a.severity === 'high' && !a.acknowledged
      );
      if (unacknowledgedHighAlerts.length > 0) {
        const latest = unacknowledgedHighAlerts[0];
        if (latestAlert?.id !== latest.id) {
          // Use setTimeout to defer setState to avoid cascading renders
          setTimeout(() => {
            setLatestAlert(latest);
            setSnackbarOpen(true);
            playAlertSound();
          }, 0);
        }
      }
    }
  }, [hasHighRisk, alerts, showSnackbar, latestAlert, playAlertSound]);

  const handleAcknowledge = async (alertId: string) => {
    setProcessingId(alertId);
    try {
      await acknowledgeAlert(alertId);
    } finally {
      setProcessingId(null);
    }
  };

  const handleIgnore = async (alertId: string) => {
    setProcessingId(alertId);
    try {
      await ignoreAlert(alertId);
    } finally {
      setProcessingId(null);
    }
  };

  const handleResolve = async (alertId: string) => {
    setProcessingId(alertId);
    try {
      await resolveAlert(alertId);
    } finally {
      setProcessingId(null);
    }
  };

  const formatTime = (dateString: string) => {
    const date = new Date(dateString);
    return date.toLocaleTimeString('zh-CN', {
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const activeAlerts = alerts.filter((a) => !a.acknowledged);
  const displayedAlerts = expanded ? activeAlerts : activeAlerts.slice(0, maxVisible);

  if (alerts.length === 0) {
    return null;
  }

  return (
    <>
      {/* Floating notification button */}
      <Paper
        elevation={3}
        sx={{
          position: 'fixed',
          top: 80,
          right: drawerOpen => drawerOpen ? 380 : 16,
          zIndex: 1000,
          borderRadius: 2,
          overflow: 'hidden',
          minWidth: 300,
          maxWidth: 400,
          transition: 'right 0.3s ease',
        }}
      >
        {/* Header */}
        <Box
          sx={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            p: 1.5,
            bgcolor: hasHighRisk ? 'error.main' : 'primary.main',
            color: 'white',
            cursor: 'pointer',
          }}
          onClick={() => setExpanded(!expanded)}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <Badge badgeContent={alertStatistics.activeAlerts} color="error">
              <NotificationsIcon />
            </Badge>
            <Typography variant="subtitle1" sx={{ fontWeight: 'bold' }}>
              预警通知
            </Typography>
            {hasHighRisk && (
              <Chip
                label="高风险"
                size="small"
                sx={{
                  bgcolor: 'white',
                  color: 'error.main',
                  fontWeight: 'bold',
                  height: 24,
                }}
              />
            )}
          </Box>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
            <Tooltip title="刷新">
              <IconButton
                size="small"
                onClick={(e) => {
                  e.stopPropagation();
                  refreshAlerts();
                }}
                sx={{ color: 'white' }}
              >
                <CloseIcon fontSize="small" />
              </IconButton>
            </Tooltip>
            <IconButton size="small" sx={{ color: 'white' }}>
              {expanded ? <ExpandLessIcon /> : <ExpandMoreIcon />}
            </IconButton>
          </Box>
        </Box>

        {/* Alert list */}
        <Collapse in={expanded}>
          <List sx={{ p: 0, maxHeight: 400, overflow: 'auto' }}>
            {displayedAlerts.length === 0 ? (
              <ListItem>
                <ListItemText
                  primary="暂无活跃预警"
                  sx={{ '& .MuiListItemText-primary': { color: 'text.secondary', textAlign: 'center' } }}
                />
              </ListItem>
            ) : (
              displayedAlerts.map((alert, index) => {
                const config = getSeverityConfig(alert.severity);
                return (
                  <React.Fragment key={alert.id}>
                    {index > 0 && <Divider />}
                    <ListItem
                      sx={{
                        bgcolor: alert.acknowledged ? 'grey.100' : config.bgColor,
                        borderLeft: `4px solid ${config.borderColor}`,
                        flexDirection: 'column',
                        alignItems: 'stretch',
                        py: 1.5,
                      }}
                    >
                      <Box sx={{ display: 'flex', alignItems: 'flex-start', gap: 1 }}>
                        <ListItemIcon sx={{ minWidth: 36 }}>
                          {config.icon}
                        </ListItemIcon>
                        <Box sx={{ flex: 1 }}>
                          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 0.5 }}>
                            <Chip
                              label={config.label}
                              size="small"
                              sx={{
                                bgcolor: config.bgColor,
                                color: config.color,
                                border: `1px solid ${config.borderColor}`,
                                fontWeight: 'bold',
                                height: 20,
                                fontSize: '0.7rem',
                              }}
                            />
                            <Typography variant="caption" color="text.secondary">
                              {formatTime(alert.created_at)}
                            </Typography>
                          </Box>
                          <Typography variant="body2" sx={{ wordBreak: 'break-word' }}>
                            {alert.message}
                          </Typography>
                          {alert.conflicts.length > 0 && (
                            <Typography variant="caption" color="text.secondary" sx={{ mt: 0.5, display: 'block' }}>
                              涉及 {alert.conflicts.length} 个冲突
                            </Typography>
                          )}
                        </Box>
                      </Box>

                      {/* Action buttons */}
                      {!alert.acknowledged && (
                        <Box
                          sx={{
                            display: 'flex',
                            justifyContent: 'flex-end',
                            gap: 1,
                            mt: 1,
                            px: 5,
                          }}
                        >
                          <Tooltip title="确认预警">
                            <Button
                              size="small"
                              variant="outlined"
                              color="primary"
                              startIcon={<CheckCircleIcon />}
                              onClick={() => handleAcknowledge(alert.id)}
                              disabled={processingId === alert.id}
                              sx={{ minWidth: 'auto', px: 1.5 }}
                            >
                              确认
                            </Button>
                          </Tooltip>
                          <Tooltip title="忽略此预警">
                            <Button
                              size="small"
                              variant="outlined"
                              color="warning"
                              startIcon={<CancelIcon />}
                              onClick={() => handleIgnore(alert.id)}
                              disabled={processingId === alert.id}
                              sx={{ minWidth: 'auto', px: 1.5 }}
                            >
                              忽略
                            </Button>
                          </Tooltip>
                          <Tooltip title="解决预警">
                            <Button
                              size="small"
                              variant="outlined"
                              color="success"
                              startIcon={<DeleteIcon />}
                              onClick={() => handleResolve(alert.id)}
                              disabled={processingId === alert.id}
                              sx={{ minWidth: 'auto', px: 1.5 }}
                            >
                              解决
                            </Button>
                          </Tooltip>
                        </Box>
                      )}

                      {alert.acknowledged && (
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mt: 1, px: 5 }}>
                          <CheckCircleIcon color="success" fontSize="small" />
                          <Typography variant="caption" color="success.main">
                            已确认
                          </Typography>
                        </Box>
                      )}
                    </ListItem>
                  </React.Fragment>
                );
              })
            )}
          </List>

          {/* Show more button */}
          {activeAlerts.length > maxVisible && !expanded && (
            <Box sx={{ p: 1, textAlign: 'center' }}>
              <Button
                size="small"
                onClick={() => setExpanded(true)}
                startIcon={<ExpandMoreIcon />}
              >
                查看全部 {activeAlerts.length} 条预警
              </Button>
            </Box>
          )}

          {/* Statistics */}
          <Box
            sx={{
              p: 1.5,
              bgcolor: 'grey.50',
              borderTop: '1px solid',
              borderColor: 'divider',
            }}
          >
            <Box sx={{ display: 'flex', justifyContent: 'space-around', textAlign: 'center' }}>
              <Box>
                <Typography variant="h6" color="error.main">
                  {alertStatistics.highAlerts}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  高风险
                </Typography>
              </Box>
              <Box>
                <Typography variant="h6" color="warning.main">
                  {alertStatistics.mediumAlerts}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  中风险
                </Typography>
              </Box>
              <Box>
                <Typography variant="h6" color="info.main">
                  {alertStatistics.lowAlerts}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  低风险
                </Typography>
              </Box>
            </Box>
          </Box>
        </Collapse>
      </Paper>

      {/* Snackbar for new high-risk alerts */}
      <Snackbar
        open={snackbarOpen}
        autoHideDuration={6000}
        onClose={() => setSnackbarOpen(false)}
        anchorOrigin={{ vertical: 'top', horizontal: 'center' }}
        slots={{ transition: Slide }}
      >
        <MuiAlert
          severity="error"
          variant="filled"
          onClose={() => setSnackbarOpen(false)}
          icon={<ErrorIcon />}
          sx={{ width: '100%' }}
        >
          <Typography variant="subtitle2">高风险预警！</Typography>
          <Typography variant="body2">{latestAlert?.message}</Typography>
        </MuiAlert>
      </Snackbar>
    </>
  );
};

export default AlertNotification;

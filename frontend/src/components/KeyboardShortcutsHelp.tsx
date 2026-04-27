import React, { memo } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  Box,
  Typography,
  Chip,
  Divider,
  IconButton,
} from '@mui/material';
import CloseIcon from '@mui/icons-material/Close';
import KeyboardIcon from '@mui/icons-material/Keyboard';
import { useTranslation } from 'react-i18next';

interface ShortcutItem {
  key: string;
  description: string;
}

interface ShortcutGroup {
  title: string;
  shortcuts: ShortcutItem[];
}

interface KeyboardShortcutsHelpProps {
  open: boolean;
  onClose: () => void;
}

const KeyboardShortcutsHelp: React.FC<KeyboardShortcutsHelpProps> = memo(({ open, onClose }) => {
  const { t } = useTranslation();

  // 快捷键分组
  const shortcutGroups: ShortcutGroup[] = [
    {
      title: t('shortcuts.group.view'),
      shortcuts: [
        { key: '+ / =', description: t('shortcuts.zoomIn') },
        { key: '-', description: t('shortcuts.zoomOut') },
        { key: 'R', description: t('shortcuts.resetView') },
        { key: '0', description: t('shortcuts.resetZoom') },
      ],
    },
    {
      title: t('shortcuts.group.selection'),
      shortcuts: [
        { key: 'Esc', description: t('shortcuts.cancelSelection') },
        { key: '↑', description: t('shortcuts.navigateUp') },
        { key: '↓', description: t('shortcuts.navigateDown') },
        { key: '←', description: t('shortcuts.navigateLeft') },
        { key: '→', description: t('shortcuts.navigateRight') },
      ],
    },
    {
      title: t('shortcuts.group.navigation'),
      shortcuts: [
        { key: 'Tab', description: t('shortcuts.nextTab') },
        { key: 'Shift + Tab', description: t('shortcuts.prevTab') },
        { key: 'M', description: t('shortcuts.toggleDrawer') },
        { key: '?', description: t('shortcuts.showHelp') },
      ],
    },
    {
      title: t('shortcuts.group.beds'),
      shortcuts: [
        { key: '1-9', description: t('shortcuts.selectBedByNumber') },
        { key: 'Ctrl + S', description: t('shortcuts.saveRules') },
      ],
    },
  ];

  return (
    <Dialog
      open={open}
      onClose={onClose}
      maxWidth="sm"
      fullWidth
      aria-labelledby="keyboard-shortcuts-dialog-title"
    >
      <DialogTitle id="keyboard-shortcuts-dialog-title">
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <KeyboardIcon color="primary" />
          <Typography variant="h6">{t('shortcuts.title')}</Typography>
        </Box>
        <IconButton
          aria-label="close"
          onClick={onClose}
          sx={{
            position: 'absolute',
            right: 8,
            top: 8,
            color: 'grey.500',
          }}
        >
          <CloseIcon />
        </IconButton>
      </DialogTitle>

      <DialogContent dividers>
        {shortcutGroups.map((group, groupIndex) => (
          <Box key={groupIndex} sx={{ mb: groupIndex < shortcutGroups.length - 1 ? 3 : 0 }}>
            <Typography
              variant="subtitle2"
              color="primary"
              sx={{ mb: 1, fontWeight: 'bold' }}
            >
              {group.title}
            </Typography>
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
              {group.shortcuts.map((shortcut, shortcutIndex) => (
                <Box
                  key={shortcutIndex}
                  sx={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    py: 0.5,
                  }}
                >
                  <Typography variant="body2" color="text.secondary">
                    {shortcut.description}
                  </Typography>
                  <Chip
                    label={shortcut.key}
                    size="small"
                    variant="outlined"
                    sx={{
                      minWidth: 60,
                      fontFamily: 'monospace',
                      fontWeight: 'bold',
                      bgcolor: 'action.hover',
                    }}
                  />
                </Box>
              ))}
            </Box>
            {groupIndex < shortcutGroups.length - 1 && (
              <Divider sx={{ mt: 2 }} />
            )}
          </Box>
        ))}
      </DialogContent>

      <DialogActions>
        <Button onClick={onClose} color="primary">
          {t('common.close')}
        </Button>
      </DialogActions>
    </Dialog>
  );
});

KeyboardShortcutsHelp.displayName = 'KeyboardShortcutsHelp';

export default KeyboardShortcutsHelp;
import { IconButton, Tooltip } from '@mui/material';
import Brightness7Icon from '@mui/icons-material/Brightness7';
import Brightness4Icon from '@mui/icons-material/Brightness4';
import { useThemeContext } from '../theme';

interface ThemeToggleProps {
  showTooltip?: boolean;
}

// 主题切换按钮组件
export function ThemeToggle({ showTooltip = true }: ThemeToggleProps) {
  const { mode, toggleTheme } = useThemeContext();

  const button = (
    <IconButton
      onClick={toggleTheme}
      color="inherit"
      aria-label={mode === 'light' ? '切换到深色模式' : '切换到浅色模式'}
      sx={{
        transition: 'transform 0.3s ease',
        '&:hover': {
          transform: 'rotate(180deg)',
        },
      }}
    >
      {mode === 'light' ? (
        <Brightness4Icon />
      ) : (
        <Brightness7Icon />
      )}
    </IconButton>
  );

  if (showTooltip) {
    return (
      <Tooltip title={mode === 'light' ? '切换到深色模式' : '切换到浅色模式'}>
        {button}
      </Tooltip>
    );
  }

  return button;
}

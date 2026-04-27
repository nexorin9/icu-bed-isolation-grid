import { createTheme, type ThemeOptions } from '@mui/material/styles';

// 浅色主题配置
const lightOptions: ThemeOptions = {
  palette: {
    mode: 'light',
    primary: {
      main: '#1976d2',
      light: '#42a5f5',
      dark: '#1565c0',
      contrastText: '#ffffff',
    },
    secondary: {
      main: '#dc004e',
      light: '#ff5c8a',
      dark: '#a30034',
      contrastText: '#ffffff',
    },
    background: {
      default: '#f5f5f5',
      paper: '#ffffff',
    },
    text: {
      primary: 'rgba(0, 0, 0, 0.87)',
      secondary: 'rgba(0, 0, 0, 0.6)',
    },
    divider: 'rgba(0, 0, 0, 0.12)',
  },
  typography: {
    fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
    h1: { fontSize: '2rem', fontWeight: 500 },
    h2: { fontSize: '1.5rem', fontWeight: 500 },
    h3: { fontSize: '1.25rem', fontWeight: 500 },
    h4: { fontSize: '1rem', fontWeight: 500 },
    h5: { fontSize: '0.875rem', fontWeight: 500 },
    h6: { fontSize: '0.75rem', fontWeight: 500 },
  },
  shape: {
    borderRadius: 8,
  },
  components: {
    MuiCard: {
      styleOverrides: {
        root: {
          boxShadow: '0 2px 8px rgba(0, 0, 0, 0.1)',
        },
      },
    },
    MuiButton: {
      styleOverrides: {
        root: {
          textTransform: 'none',
        },
      },
    },
  },
  breakpoints: {
    values: {
      xs: 0,
      sm: 600,
      md: 960,
      lg: 1280,
      xl: 1920,
    },
  },
};

export const lightTheme = createTheme(lightOptions);

// 床位状态颜色（扩展属性）
export const lightBedColors = {
  empty: '#4caf50',        // 绿色 - 空床位
  emptyBg: '#e8f5e9',
  occupied: '#2196f3',     // 蓝色 - 已占用
  occupiedBg: '#e3f2fd',
  reserved: '#ff9800',     // 橙色 - 预留
  reservedBg: '#fff3e0',
  cleaning: '#9c27b0',     // 紫色 - 清洁中
  cleaningBg: '#f3e5f5',
  blocked: '#f44336',      // 红色 - 已封锁
  blockedBg: '#ffebee',
};

// 感染状态颜色
export const lightInfectionColors = {
  none: '#4caf50',         // 绿色 - 无感染
  suspected: '#ff9800',    // 橙色 - 疑似
  confirmed: '#f44336',    // 红色 - 确诊
  colonized: '#9c27b0',    // 紫色 - 定植
  cleared: '#2196f3',      // 蓝色 - 已清除
};

// 免疫状态颜色
export const lightImmuneColors = {
  normal: '#4caf50',       // 绿色 - 正常
  suppressed: '#ff9800',   // 橙色 - 免疫抑制
  compromised: '#f44336',  // 红色 - 免疫缺陷
};

// 冲突严重程度颜色
export const lightConflictColors = {
  high: '#f44336',         // 红色 - 高风险
  medium: '#ff9800',       // 橙色 - 中风险
  low: '#2196f3',          // 蓝色 - 低风险
};

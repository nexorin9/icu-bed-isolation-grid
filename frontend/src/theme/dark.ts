import { createTheme, type ThemeOptions } from '@mui/material/styles';

// 深色主题配置
const darkOptions: ThemeOptions = {
  palette: {
    mode: 'dark',
    primary: {
      main: '#90caf9',
      light: '#b6d4e8',
      dark: '#5d99c6',
      contrastText: '#000000',
    },
    secondary: {
      main: '#f48fb1',
      light: '#ffc1d3',
      dark: '#c45c7d',
      contrastText: '#000000',
    },
    background: {
      default: '#121212',
      paper: '#1e1e1e',
    },
    text: {
      primary: 'rgba(255, 255, 255, 0.87)',
      secondary: 'rgba(255, 255, 255, 0.6)',
    },
    divider: 'rgba(255, 255, 255, 0.12)',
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
          boxShadow: '0 2px 8px rgba(0, 0, 0, 0.3)',
          backgroundColor: '#1e1e1e',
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
    MuiDrawer: {
      styleOverrides: {
        paper: {
          backgroundColor: '#1e1e1e',
        },
      },
    },
    MuiAppBar: {
      styleOverrides: {
        root: {
          backgroundColor: '#1e1e1e',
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

export const darkTheme = createTheme(darkOptions);

// 床位状态颜色（扩展属性）
export const darkBedColors = {
  empty: '#66bb6a',        // 绿色 - 空床位
  emptyBg: '#1b5e20',
  occupied: '#64b5f6',     // 蓝色 - 已占用
  occupiedBg: '#0d47a1',
  reserved: '#ffb74d',     // 橙色 - 预留
  reservedBg: '#e65100',
  cleaning: '#ba68c8',     // 紫色 - 清洁中
  cleaningBg: '#4a148c',
  blocked: '#ef5350',      // 红色 - 已封锁
  blockedBg: '#b71c1c',
};

// 感染状态颜色
export const darkInfectionColors = {
  none: '#66bb6a',         // 绿色 - 无感染
  suspected: '#ffb74d',    // 橙色 - 疑似
  confirmed: '#ef5350',    // 红色 - 确诊
  colonized: '#ba68c8',    // 紫色 - 定植
  cleared: '#64b5f6',      // 蓝色 - 已清除
};

// 免疫状态颜色
export const darkImmuneColors = {
  normal: '#66bb6a',       // 绿色 - 正常
  suppressed: '#ffb74d',   // 橙色 - 免疫抑制
  compromised: '#ef5350',  // 红色 - 免疫缺陷
};

// 冲突严重程度颜色
export const darkConflictColors = {
  high: '#ef5350',         // 红色 - 高风险
  medium: '#ffb74d',       // 橙色 - 中风险
  low: '#64b5f6',          // 蓝色 - 低风险
};

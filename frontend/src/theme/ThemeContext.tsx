import { createContext, useContext, useState, useEffect, useMemo, type ReactNode } from 'react';
import { ThemeProvider as MuiThemeProvider } from '@mui/material/styles';
import CssBaseline from '@mui/material/CssBaseline';
import { lightTheme } from './light';
import { darkTheme } from './dark';

// 主题类型
export type ThemeMode = 'light' | 'dark';

// 主题上下文接口
interface ThemeContextValue {
  mode: ThemeMode;
  toggleTheme: () => void;
  setMode: (mode: ThemeMode) => void;
}

// 创建主题上下文
const ThemeContext = createContext<ThemeContextValue | undefined>(undefined);

// localStorage 键名
const THEME_STORAGE_KEY = 'icu-bed-grid-theme';

// 获取初始主题
function getInitialTheme(): ThemeMode {
  // 1. 尝试从 localStorage 读取
  const stored = localStorage.getItem(THEME_STORAGE_KEY);
  if (stored === 'light' || stored === 'dark') {
    return stored;
  }

  // 2. 检测系统偏好
  if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    return 'dark';
  }

  // 3. 默认浅色主题
  return 'light';
}

// 主题提供者 Props
interface ThemeProviderProps {
  children: ReactNode;
}

// 主题提供者组件
export function ThemeProvider({ children }: ThemeProviderProps) {
  const [mode, setModeState] = useState<ThemeMode>(getInitialTheme);

  // 切换主题
  const toggleTheme = () => {
    setModeState((prev) => (prev === 'light' ? 'dark' : 'light'));
  };

  // 设置指定主题
  const setMode = (newMode: ThemeMode) => {
    setModeState(newMode);
  };

  // 持久化主题偏好
  useEffect(() => {
    localStorage.setItem(THEME_STORAGE_KEY, mode);
  }, [mode]);

  // 监听系统主题变化
  useEffect(() => {
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');

    const handleChange = (e: MediaQueryListEvent) => {
      // 仅当用户未手动设置时才跟随系统
      const stored = localStorage.getItem(THEME_STORAGE_KEY);
      if (!stored) {
        setModeState(e.matches ? 'dark' : 'light');
      }
    };

    mediaQuery.addEventListener('change', handleChange);
    return () => mediaQuery.removeEventListener('change', handleChange);
  }, []);

  // 当前主题对象
  const theme = useMemo(() => {
    return mode === 'light' ? lightTheme : darkTheme;
  }, [mode]);

  // 上下文值
  const contextValue = useMemo(() => ({
    mode,
    toggleTheme,
    setMode,
  }), [mode]);

  return (
    <ThemeContext.Provider value={contextValue}>
      <MuiThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </MuiThemeProvider>
    </ThemeContext.Provider>
  );
}

// 使用主题 Hook
export function useThemeContext(): ThemeContextValue {
  const context = useContext(ThemeContext);
  if (!context) {
    throw new Error('useThemeContext must be used within a ThemeProvider');
  }
  return context;
}

// 导出主题对象（供直接使用）
export { lightTheme, darkTheme };

import { useState, useCallback } from 'react';
import type { ReactNode } from 'react';
import { Box, CssBaseline, AppBar, Toolbar, Typography, Drawer, IconButton, Tabs, Tab, Chip } from '@mui/material';
import MenuIcon from '@mui/icons-material/Menu';
import HotelIcon from '@mui/icons-material/Hotel';
import PersonIcon from '@mui/icons-material/Person';
import GavelIcon from '@mui/icons-material/Gavel';
import SchoolIcon from '@mui/icons-material/School';
import SettingsIcon from '@mui/icons-material/Settings';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';

const DRAWER_WIDTH = 360;

interface MainLayoutProps {
  currentScenario?: string | null;
  isSimulationMode?: boolean;
  children?: ReactNode;
  onTabChange?: (tabIndex: number) => void;
  activeTab?: number;
}

function MainLayout({
  currentScenario,
  isSimulationMode,
  children,
  onTabChange,
  activeTab: externalActiveTab
}: MainLayoutProps) {
  const [drawerOpen, setDrawerOpen] = useState(true);
  const navigate = useNavigate();
  const location = useLocation();

  const getActiveTab = () => {
    if (externalActiveTab !== undefined) return externalActiveTab;
    const path = location.pathname;
    if (path === '/' || path === '/grid') return 0;
    if (path === '/patients') return 1;
    if (path === '/rules') return 2;
    if (path === '/training') return 3;
    if (path === '/settings') return 4;
    return 0;
  };

  const activeTab = getActiveTab();

  const handleDrawerToggle = useCallback(() => {
    setDrawerOpen(!drawerOpen);
  }, [drawerOpen]);

  const handleTabChange = (_event: React.SyntheticEvent, newValue: number) => {
    if (onTabChange) {
      onTabChange(newValue);
      return;
    }
    const routes = ['/grid', '/patients', '/rules', '/training', '/settings'];
    navigate(routes[newValue] || '/');
  };

  return (
    <Box sx={{ display: 'flex', height: '100vh' }}>
      <CssBaseline />
      <AppBar position="fixed" sx={{ zIndex: (theme) => theme.zIndex.drawer + 1 }}>
        <Toolbar>
          <IconButton
            color="inherit"
            aria-label="toggle drawer"
            edge="start"
            onClick={handleDrawerToggle}
            sx={{ mr: 2 }}
          >
            <MenuIcon />
          </IconButton>
          <Typography variant="h6" noWrap component="div">
            ICU 床位隔离战棋格{currentScenario ? ` - ${currentScenario}` : ''}
          </Typography>
          {isSimulationMode && (
            <Chip
              label="培训模式"
              color="primary"
              size="small"
              sx={{ ml: 2 }}
            />
          )}
        </Toolbar>
      </AppBar>

      <Box
        component="main"
        sx={{
          flexGrow: 1,
          mt: 8,
          height: 'calc(100vh - 64px)',
          overflow: 'hidden',
        }}
      >
        {children || <Outlet />}
      </Box>

      <Drawer
        anchor="right"
        open={drawerOpen}
        variant="persistent"
        sx={{
          width: DRAWER_WIDTH,
          flexShrink: 0,
          '& .MuiDrawer-paper': {
            width: DRAWER_WIDTH,
            boxSizing: 'border-box',
            mt: '64px',
            height: 'calc(100% - 64px)',
          },
        }}
      >
        <Box sx={{ borderBottom: 1, borderColor: 'divider' }}>
          <Tabs value={activeTab} onChange={handleTabChange} variant="fullWidth">
            <Tab icon={<HotelIcon />} label="床位详情" iconPosition="start" />
            <Tab icon={<PersonIcon />} label="患者管理" iconPosition="start" />
            <Tab icon={<GavelIcon />} label="规则管理" iconPosition="start" />
            <Tab icon={<SchoolIcon />} label="培训模式" iconPosition="start" />
            <Tab icon={<SettingsIcon />} label="设置" iconPosition="start" />
          </Tabs>
        </Box>
        <Box sx={{ flex: 1, overflow: 'auto' }}>
          <Outlet />
        </Box>
      </Drawer>
    </Box>
  );
}

export default MainLayout;

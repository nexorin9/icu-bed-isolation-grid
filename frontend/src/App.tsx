import { useState, useCallback, useEffect, useMemo } from 'react';
import { Routes, Route, useNavigate, useLocation } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Box, CssBaseline, AppBar, Toolbar, Typography, Drawer, IconButton, Tabs, Tab, Chip, useMediaQuery, useTheme as useMuiTheme, BottomNavigation, BottomNavigationAction, Paper, Tooltip } from '@mui/material';
import { DndProvider } from 'react-dnd';
import { HTML5Backend } from 'react-dnd-html5-backend';
import MenuIcon from '@mui/icons-material/Menu';
import HotelIcon from '@mui/icons-material/Hotel';
import PersonIcon from '@mui/icons-material/Person';
import GavelIcon from '@mui/icons-material/Gavel';
import SchoolIcon from '@mui/icons-material/School';
import SettingsIcon from '@mui/icons-material/Settings';
import CloseIcon from '@mui/icons-material/Close';
import KeyboardIcon from '@mui/icons-material/Keyboard';
import GridCanvas from './components/GridCanvas';
import BedDetailPanel from './components/BedDetailPanel';
import PatientPanel from './components/PatientPanel';
import RulePanel from './components/RulePanel';
import AlertNotification from './components/AlertNotification';
import ScenarioSelector from './components/ScenarioSelector';
import TrainingScore from './components/TrainingScore';
import SettingsPage from './pages/SettingsPage';
import { ThemeToggle } from './components/ThemeToggle';
import { ExportButton } from './components/ExportButton';
import KeyboardShortcutsHelp from './components/KeyboardShortcutsHelp';
import { GridProvider, useGrid } from './context/GridContext';
import { PatientProvider } from './context/PatientContext';
import { AlertProvider } from './context/AlertContext';
import { WebSocketProvider } from './context/WebSocketContext';
import { useKeyboardShortcuts, type KeyboardShortcut } from './hooks';
import type { Bed } from './api/beds';
import type { Patient } from './api/patients';
import type { Scenario } from './api/simulation';

// 响应式断点配置
const DRAWER_WIDTH_DESKTOP = 360;  // 桌面端侧边栏宽度
const DRAWER_WIDTH_TABLET = 320;   // 平板侧边栏宽度
const BOTTOM_NAV_HEIGHT = 56;      // 移动端底部导航高度

// 响应式 Hook：检测设备类型
function useResponsiveLayout() {
  const muiTheme = useMuiTheme();
  const isMobile = useMediaQuery(muiTheme.breakpoints.down('sm'));    // < 600px
  const isTablet = useMediaQuery(muiTheme.breakpoints.between('sm', 'lg')); // 600px - 1280px
  const isDesktop = useMediaQuery(muiTheme.breakpoints.up('lg'));     // >= 1280px

  return { isMobile, isTablet, isDesktop };
}

function AppContent() {
  const { t } = useTranslation();
  const [selectedBed, setSelectedBed] = useState<Bed | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(true);
  const [currentScenario, setCurrentScenario] = useState<Scenario | null>(null);
  const [isSimulationMode, setIsSimulationMode] = useState(false);
  const [showShortcutsHelp, setShowShortcutsHelp] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { isMobile, isTablet, isDesktop } = useResponsiveLayout();
  const { selectBed } = useGrid();

  // 根据设备类型计算侧边栏宽度
  const drawerWidth = useMemo(() => {
    if (isDesktop) return DRAWER_WIDTH_DESKTOP;
    if (isTablet) return DRAWER_WIDTH_TABLET;
    return '100%'; // 移动端全屏
  }, [isDesktop, isTablet]);

  // 移动端默认关闭侧边栏
  useEffect(() => {
    // 使用 setTimeout 延迟 setState 避免级联渲染
    const timer = setTimeout(() => {
      if (isMobile) {
        setDrawerOpen(false);
      } else {
        setDrawerOpen(true);
      }
    }, 0);
    return () => clearTimeout(timer);
  }, [isMobile]);

  const getActiveTab = () => {
    const path = location.pathname;
    if (path === '/' || path === '/grid') return 0;
    if (path === '/patients') return 1;
    if (path === '/rules') return 2;
    if (path === '/training') return 3;
    if (path === '/settings') return 4;
    return 0;
  };

  const activeTab = getActiveTab();

  const handleBedClick = useCallback((bed: Bed) => {
    setSelectedBed(bed);
    navigate('/');
    // 移动端点击床位后打开侧边栏
    if (isMobile) {
      setDrawerOpen(true);
    }
  }, [navigate, isMobile]);

  const handleDrawerClose = useCallback(() => {
    setDrawerOpen(false);
  }, []);

  const handleDrawerToggle = useCallback(() => {
    setDrawerOpen(!drawerOpen);
  }, [drawerOpen]);

  const handleTabChange = (_event: React.SyntheticEvent, newValue: number) => {
    const routes = ['/', '/patients', '/rules', '/training', '/settings'];
    navigate(routes[newValue]);
    // 移动端切换标签后关闭侧边栏
    if (isMobile) {
      setDrawerOpen(false);
    }
  };

  const handlePatientDropped = useCallback((patient: Patient, bed: Bed) => {
    console.log(`Patient ${patient.name} dropped on bed ${bed.id}`);
    setSelectedBed(bed);
  }, []);

  const handleScenarioLoaded = useCallback((scenario: Scenario) => {
    setCurrentScenario(scenario);
    setIsSimulationMode(true);
    console.log('Scenario loaded:', scenario.name);
  }, []);

  const handleSimulationStart = useCallback(() => {
    setIsSimulationMode(true);
    console.log('Simulation started');
  }, []);

  const handleSimulationStop = useCallback(() => {
    setCurrentScenario(null);
    setIsSimulationMode(false);
    console.log('Simulation stopped');
  }, []);

  const handleReset = useCallback(() => {
    console.log('Simulation reset');
  }, []);

  // 快捷键定义
  const shortcuts: KeyboardShortcut[] = useMemo(() => [
    // 视图控制
    {
      key: '+',
      description: t('shortcuts.zoomIn'),
      action: () => {
        // 缩放由 GridCanvas 内部处理
        window.dispatchEvent(new CustomEvent('grid-zoom-in'));
      },
    },
    {
      key: '=',
      description: t('shortcuts.zoomIn'),
      action: () => {
        window.dispatchEvent(new CustomEvent('grid-zoom-in'));
      },
    },
    {
      key: '-',
      description: t('shortcuts.zoomOut'),
      action: () => {
        window.dispatchEvent(new CustomEvent('grid-zoom-out'));
      },
    },
    {
      key: 'r',
      description: t('shortcuts.resetView'),
      action: () => {
        window.dispatchEvent(new CustomEvent('grid-reset-view'));
      },
    },
    {
      key: '0',
      description: t('shortcuts.resetZoom'),
      action: () => {
        window.dispatchEvent(new CustomEvent('grid-reset-view'));
      },
    },
    // 选择控制
    {
      key: 'Escape',
      description: t('shortcuts.cancelSelection'),
      action: () => {
        setSelectedBed(null);
        selectBed('');
      },
    },
    // 导航
    {
      key: 'm',
      description: t('shortcuts.toggleDrawer'),
      action: () => {
        setDrawerOpen(prev => !prev);
      },
    },
    {
      key: '?',
      description: t('shortcuts.showHelp'),
      action: () => {
        setShowShortcutsHelp(true);
      },
    },
    // 标签页导航
    {
      key: '1',
      ctrl: true,
      description: t('shortcuts.goToBeds'),
      action: () => navigate('/'),
    },
    {
      key: '2',
      ctrl: true,
      description: t('shortcuts.goToPatients'),
      action: () => navigate('/patients'),
    },
    {
      key: '3',
      ctrl: true,
      description: t('shortcuts.goToRules'),
      action: () => navigate('/rules'),
    },
    {
      key: '4',
      ctrl: true,
      description: t('shortcuts.goToTraining'),
      action: () => navigate('/training'),
    },
    {
      key: '5',
      ctrl: true,
      description: t('shortcuts.goToSettings'),
      action: () => navigate('/settings'),
    },
  ], [t, navigate, selectBed]);

  // 启用快捷键
  useKeyboardShortcuts({ shortcuts, enabled: true });

  // 计算主内容区域样式
  const mainContentStyle = useMemo(() => {
    const baseStyle = {
      flexGrow: 1,
      overflow: 'hidden' as const,
    };

    if (isMobile) {
      return {
        ...baseStyle,
        mt: 8,
        height: `calc(100vh - ${64 + BOTTOM_NAV_HEIGHT}px)`, // 减去 AppBar 和底部导航高度
      };
    }

    if (isTablet) {
      return {
        ...baseStyle,
        mt: 8,
        height: 'calc(100vh - 64px)',
        mr: drawerOpen ? `${DRAWER_WIDTH_TABLET}px` : 0,
        transition: 'margin-right 225ms cubic-bezier(0.0, 0, 0.2, 1)',
      };
    }

    // 桌面端
    return {
      ...baseStyle,
      mt: 8,
      height: 'calc(100vh - 64px)',
      mr: drawerOpen ? `${DRAWER_WIDTH_DESKTOP}px` : 0,
      transition: 'margin-right 225ms cubic-bezier(0.0, 0, 0.2, 1)',
    };
  }, [isMobile, isTablet, drawerOpen]);

  // 移动端底部导航
  const renderBottomNavigation = () => (
    <Paper
      sx={{
        position: 'fixed',
        bottom: 0,
        left: 0,
        right: 0,
        height: BOTTOM_NAV_HEIGHT,
        zIndex: (muiTheme) => muiTheme.zIndex.appBar + 1,
        display: { xs: 'flex', sm: 'none' },
      }}
      elevation={3}
    >
      <BottomNavigation
        value={activeTab}
        onChange={(_event, newValue) => {
          const routes = ['/', '/patients', '/rules', '/training', '/settings'];
          navigate(routes[newValue]);
        }}
        showLabels
        sx={{ width: '100%', height: '100%' }}
      >
        <BottomNavigationAction label={t('mobile.bottomNav.beds')} icon={<HotelIcon />} />
        <BottomNavigationAction label={t('mobile.bottomNav.patients')} icon={<PersonIcon />} />
        <BottomNavigationAction label={t('mobile.bottomNav.rules')} icon={<GavelIcon />} />
        <BottomNavigationAction label={t('mobile.bottomNav.training')} icon={<SchoolIcon />} />
        <BottomNavigationAction label={t('mobile.bottomNav.settings')} icon={<SettingsIcon />} />
      </BottomNavigation>
    </Paper>
  );

  // 移动端侧边栏（全屏模态）
  const renderMobileDrawer = () => (
    <Drawer
      anchor="bottom"
      open={drawerOpen}
      onClose={handleDrawerClose}
      ModalProps={{
        keepMounted: true, // 提升移动端性能
      }}
      sx={{
        '& .MuiDrawer-paper': {
          height: '80vh',
          borderTopLeftRadius: 16,
          borderTopRightRadius: 16,
        },
      }}
    >
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', p: 2, borderBottom: 1, borderColor: 'divider' }}>
        <Typography variant="h6">
          {activeTab === 0 && t('navigation.bedDetail')}
          {activeTab === 1 && t('navigation.patientManagement')}
          {activeTab === 2 && t('navigation.ruleManagement')}
          {activeTab === 3 && t('navigation.trainingModeTitle')}
          {activeTab === 4 && t('navigation.settingsTitle')}
        </Typography>
        <IconButton onClick={handleDrawerClose}>
          <CloseIcon />
        </IconButton>
      </Box>
      <Box sx={{ flex: 1, overflow: 'auto' }}>
        {activeTab === 0 && selectedBed && <BedDetailPanel bed={selectedBed} onClose={handleDrawerClose} />}
        {activeTab === 0 && !selectedBed && (
          <Box sx={{ p: 2, textAlign: 'center', color: 'text.secondary' }}>
            {t('bed.detail.clickBedPrompt')}
          </Box>
        )}
        {activeTab === 1 && <PatientPanel />}
        {activeTab === 2 && <RulePanel />}
        {activeTab === 3 && (
          <Box sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
            <Box sx={{ flex: isSimulationMode ? '0 0 auto' : '1 1 auto', overflow: 'auto' }}>
              <ScenarioSelector
                onScenarioLoaded={handleScenarioLoaded}
                onSimulationStart={handleSimulationStart}
                onSimulationStop={handleSimulationStop}
                onReset={handleReset}
              />
            </Box>
            {isSimulationMode && (
              <Box sx={{ flex: '1 1 auto', overflow: 'auto', borderTop: 1, borderColor: 'divider' }}>
                <TrainingScore
                  scenario={currentScenario}
                  isSimulationMode={isSimulationMode}
                  onStop={handleSimulationStop}
                  onReset={handleReset}
                />
              </Box>
            )}
          </Box>
        )}
        {activeTab === 4 && <SettingsPage />}
      </Box>
    </Drawer>
  );

  // 平板/桌面端侧边栏
  const renderDesktopDrawer = () => (
    <Drawer
      anchor="right"
      open={drawerOpen}
      variant={isDesktop ? 'persistent' : 'temporary'}
      onClose={isTablet ? handleDrawerClose : undefined}
      sx={{
        width: drawerWidth,
        flexShrink: 0,
        display: { xs: 'none', sm: 'block' },
        '& .MuiDrawer-paper': {
          width: drawerWidth,
          boxSizing: 'border-box',
          mt: '64px',
          height: 'calc(100% - 64px)',
        },
      }}
    >
      <Box sx={{ borderBottom: 1, borderColor: 'divider' }}>
        <Tabs value={activeTab} onChange={handleTabChange} variant="fullWidth">
          <Tooltip title={t('navigation.bedDetail')}>
            <Tab icon={<HotelIcon />} label={isTablet ? '' : t('navigation.bedDetail')} iconPosition="start" />
          </Tooltip>
          <Tooltip title={t('navigation.patientManagement')}>
            <Tab icon={<PersonIcon />} label={isTablet ? '' : t('navigation.patientManagement')} iconPosition="start" />
          </Tooltip>
          <Tooltip title={t('navigation.ruleManagement')}>
            <Tab icon={<GavelIcon />} label={isTablet ? '' : t('navigation.ruleManagement')} iconPosition="start" />
          </Tooltip>
          <Tooltip title={t('navigation.trainingModeTitle')}>
            <Tab icon={<SchoolIcon />} label={isTablet ? '' : t('navigation.trainingModeTitle')} iconPosition="start" />
          </Tooltip>
          <Tooltip title={t('navigation.settingsTitle')}>
            <Tab icon={<SettingsIcon />} label={isTablet ? '' : t('navigation.settingsTitle')} iconPosition="start" />
          </Tooltip>
        </Tabs>
      </Box>
      <Box sx={{ flex: 1, overflow: 'auto' }}>
        {activeTab === 0 && selectedBed && <BedDetailPanel bed={selectedBed} onClose={handleDrawerClose} />}
        {activeTab === 0 && !selectedBed && (
          <Box sx={{ p: 2, textAlign: 'center', color: 'text.secondary' }}>
            {t('bed.detail.clickBedPrompt')}
          </Box>
        )}
        {activeTab === 1 && <PatientPanel />}
        {activeTab === 2 && <RulePanel />}
        {activeTab === 3 && (
          <Box sx={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
            <Box sx={{ flex: isSimulationMode ? '0 0 auto' : '1 1 auto', overflow: 'auto' }}>
              <ScenarioSelector
                onScenarioLoaded={handleScenarioLoaded}
                onSimulationStart={handleSimulationStart}
                onSimulationStop={handleSimulationStop}
                onReset={handleReset}
              />
            </Box>
            {isSimulationMode && (
              <Box sx={{ flex: '1 1 auto', overflow: 'auto', borderTop: 1, borderColor: 'divider' }}>
                <TrainingScore
                  scenario={currentScenario}
                  isSimulationMode={isSimulationMode}
                  onStop={handleSimulationStop}
                  onReset={handleReset}
                />
              </Box>
            )}
          </Box>
        )}
        {activeTab === 4 && <SettingsPage />}
      </Box>
    </Drawer>
  );

  return (
    <DndProvider backend={HTML5Backend}>
      <Box sx={{ display: 'flex', height: '100vh' }}>
        <CssBaseline />
        <AppBar position="fixed" sx={{ zIndex: (muiTheme) => muiTheme.zIndex.drawer + 1 }}>
          <Toolbar>
            {/* 移动端不显示菜单按钮，使用底部导航 */}
            {!isMobile && (
              <IconButton
                color="inherit"
                aria-label="toggle drawer"
                edge="start"
                onClick={handleDrawerToggle}
                sx={{ mr: 2 }}
              >
                <MenuIcon />
              </IconButton>
            )}
            <Typography variant="h6" noWrap component="div" sx={{ flexGrow: isMobile ? 1 : 0 }}>
              {currentScenario ? t('app.titleWithScenario', { scenario: currentScenario.name }) : t('app.title')}
            </Typography>
            {isSimulationMode && (
              <Chip
                label={t('app.trainingMode')}
                color="primary"
                size="small"
                sx={{ ml: 2 }}
              />
            )}
            {/* 导出按钮 */}
            <ExportButton
              gridConfig={{ rows: 6, cols: 8 }}
              variant="icon"
              size="small"
            />
            {/* 快捷键帮助按钮 */}
            <Tooltip title={t('shortcuts.showHelp')}>
              <IconButton
                color="inherit"
                onClick={() => setShowShortcutsHelp(true)}
                size="small"
              >
                <KeyboardIcon />
              </IconButton>
            </Tooltip>
            {/* 主题切换按钮 */}
            <ThemeToggle />
          </Toolbar>
        </AppBar>

        <Box
          component="main"
          sx={mainContentStyle}
        >
          <Routes>
            <Route
              path="/"
              element={
                <Box sx={{ height: '100%', position: 'relative' }}>
                  <GridCanvas onBedClick={handleBedClick} onPatientDropped={handlePatientDropped} />
                  <AlertNotification showSnackbar={true} maxVisible={3} />
                </Box>
              }
            />
            <Route path="/grid" element={
              <Box sx={{ height: '100%', position: 'relative' }}>
                <GridCanvas onBedClick={handleBedClick} onPatientDropped={handlePatientDropped} />
                <AlertNotification showSnackbar={true} maxVisible={3} />
              </Box>
            } />
            {/* 移动端：患者/规则/培训/设置页面在侧边栏显示 */}
            <Route path="/patients" element={
              isMobile ? (
                <Box sx={{ height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'text.secondary' }}>
                  <Typography>{t('common.mobileNavHint', { page: t('navigation.patients') })}</Typography>
                </Box>
              ) : (
                <Box sx={{ height: '100%', p: 2 }}><PatientPanel /></Box>
              )
            } />
            <Route path="/rules" element={
              isMobile ? (
                <Box sx={{ height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'text.secondary' }}>
                  <Typography>{t('common.mobileNavHint', { page: t('navigation.rules') })}</Typography>
                </Box>
              ) : (
                <Box sx={{ height: '100%', p: 2 }}><RulePanel /></Box>
              )
            } />
            <Route path="/training" element={
              isMobile ? (
                <Box sx={{ height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'text.secondary' }}>
                  <Typography>{t('common.mobileNavHint', { page: t('navigation.training') })}</Typography>
                </Box>
              ) : null
            } />
            <Route path="/settings" element={
              isMobile ? (
                <Box sx={{ height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'text.secondary' }}>
                  <Typography>{t('common.mobileNavHint', { page: t('navigation.settings') })}</Typography>
                </Box>
              ) : null
            } />
          </Routes>
        </Box>

        {/* 移动端底部导航 */}
        {isMobile && renderBottomNavigation()}

        {/* 移动端侧边栏 */}
        {isMobile && renderMobileDrawer()}

        {/* 平板/桌面端侧边栏 */}
        {!isMobile && renderDesktopDrawer()}

        {/* 快捷键帮助对话框 */}
        <KeyboardShortcutsHelp
          open={showShortcutsHelp}
          onClose={() => setShowShortcutsHelp(false)}
        />
      </Box>
    </DndProvider>
  );
}

function App() {
  return (
    <AlertProvider>
      <PatientProvider>
        <GridProvider>
          <WebSocketProvider>
            <AppContent />
          </WebSocketProvider>
        </GridProvider>
      </PatientProvider>
    </AlertProvider>
  );
}

export default App;
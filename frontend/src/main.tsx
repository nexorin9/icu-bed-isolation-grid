import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import { DndProvider } from 'react-dnd';
import { HTML5Backend } from 'react-dnd-html5-backend';
import App from './App';
import { ThemeProvider } from './theme';
import { GridProvider } from './context/GridContext';
import { PatientProvider } from './context/PatientContext';
import { AlertProvider } from './context/AlertContext';
import { WebSocketProvider } from './context/WebSocketContext';
import { LanguageProvider } from './context/LanguageContext';
import ErrorBoundary from './components/ErrorBoundary';
import './locales'; // Initialize i18n
import './index.css';

// 全局错误处理函数
const handleGlobalError = (error: Error, errorInfo: React.ErrorInfo) => {
  // 记录错误到控制台
  console.error('Application Error:', error);
  console.error('Component Stack:', errorInfo.componentStack);

  // 可选：发送错误到日志服务
  // 在生产环境中，可以将错误发送到日志收集服务
};

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ErrorBoundary onError={handleGlobalError}>
      <BrowserRouter>
        <ThemeProvider>
          <LanguageProvider>
            <DndProvider backend={HTML5Backend}>
              <AlertProvider>
                <PatientProvider>
                  <GridProvider>
                    <WebSocketProvider>
                      <App />
                    </WebSocketProvider>
                  </GridProvider>
                </PatientProvider>
              </AlertProvider>
            </DndProvider>
          </LanguageProvider>
        </ThemeProvider>
      </BrowserRouter>
    </ErrorBoundary>
  </StrictMode>,
);

import React from 'react';
import { Box, Typography, Button } from '@mui/material';
import {
  Bed as BedIcon,
  Person as PersonIcon,
  Rule as RuleIcon,
  Warning as WarningIcon,
  Search as SearchIcon,
  Error as ErrorIcon,
  CloudOff as CloudOffIcon,
  Inbox as InboxIcon,
} from '@mui/icons-material';

/**
 * 空状态类型
 */
export type EmptyStateType =
  | 'beds'
  | 'patients'
  | 'rules'
  | 'conflicts'
  | 'alerts'
  | 'search'
  | 'error'
  | 'offline'
  | 'default';

interface EmptyStateProps {
  type?: EmptyStateType;
  title?: string;
  message?: string;
  icon?: React.ReactNode;
  action?: {
    label: string;
    onClick: () => void;
  };
}

/**
 * 获取默认图标
 */
const getDefaultIcon = (type: EmptyStateType): React.ReactNode => {
  const iconSx = { fontSize: 64, color: 'text.disabled' };
  switch (type) {
    case 'beds':
      return <BedIcon sx={iconSx} />;
    case 'patients':
      return <PersonIcon sx={iconSx} />;
    case 'rules':
      return <RuleIcon sx={iconSx} />;
    case 'conflicts':
      return <WarningIcon sx={iconSx} />;
    case 'alerts':
      return <WarningIcon sx={iconSx} />;
    case 'search':
      return <SearchIcon sx={iconSx} />;
    case 'error':
      return <ErrorIcon sx={{ fontSize: 64, color: 'error.main' }} />;
    case 'offline':
      return <CloudOffIcon sx={iconSx} />;
    default:
      return <InboxIcon sx={iconSx} />;
  }
};

/**
 * 获取默认标题
 */
const getDefaultTitle = (type: EmptyStateType): string => {
  switch (type) {
    case 'beds':
      return '暂无床位数据';
    case 'patients':
      return '暂无患者数据';
    case 'rules':
      return '暂无隔离规则';
    case 'conflicts':
      return '无约束冲突';
    case 'alerts':
      return '无预警信息';
    case 'search':
      return '未找到匹配结果';
    case 'error':
      return '加载失败';
    case 'offline':
      return '网络连接断开';
    default:
      return '暂无数据';
  }
};

/**
 * 获取默认消息
 */
const getDefaultMessage = (type: EmptyStateType): string => {
  switch (type) {
    case 'beds':
      return '请初始化床位网格以开始使用';
    case 'patients':
      return '当前没有患者信息，请添加患者';
    case 'rules':
      return '请添加隔离规则以启用约束检测';
    case 'conflicts':
      return '当前床位分配满足所有隔离约束';
    case 'alerts':
      return '当前没有需要处理的预警';
    case 'search':
      return '请尝试使用其他关键词搜索';
    case 'error':
      return '数据加载失败，请稍后重试';
    case 'offline':
      return '请检查网络连接后重试';
    default:
      return '暂无数据显示';
  }
};

/**
 * 空状态组件
 * 用于显示无数据、加载失败、离线等状态
 */
const EmptyState: React.FC<EmptyStateProps> = ({
  type = 'default',
  title,
  message,
  icon,
  action,
}) => {
  const displayIcon = icon || getDefaultIcon(type);
  const displayTitle = title || getDefaultTitle(type);
  const displayMessage = message || getDefaultMessage(type);

  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        py: 6,
        px: 3,
        textAlign: 'center',
      }}
    >
      <Box
        sx={{
          mb: 2,
          opacity: 0.6,
        }}
      >
        {displayIcon}
      </Box>

      <Typography
        variant="h6"
        color="text.primary"
        gutterBottom
      >
        {displayTitle}
      </Typography>

      <Typography
        variant="body2"
        color="text.secondary"
        sx={{ maxWidth: 400, mb: action ? 2 : 0 }}
      >
        {displayMessage}
      </Typography>

      {action && (
        <Button
          variant="contained"
          color="primary"
          onClick={action.onClick}
          sx={{ mt: 1 }}
        >
          {action.label}
        </Button>
      )}
    </Box>
  );
};

export default EmptyState;

/**
 * 加载状态组件
 */
interface LoadingStateProps {
  message?: string;
}

export const LoadingState: React.FC<LoadingStateProps> = ({ message = '加载中...' }) => (
  <Box
    sx={{
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      justifyContent: 'center',
      py: 6,
      px: 3,
    }}
  >
    <Box
      sx={{
        width: 40,
        height: 40,
        borderRadius: '50%',
        border: '3px solid',
        borderColor: 'primary.main',
        borderTopColor: 'transparent',
        animation: 'spin 1s linear infinite',
        '@keyframes spin': {
          '0%': { transform: 'rotate(0deg)' },
          '100%': { transform: 'rotate(360deg)' },
        },
      }}
    />
    <Typography
      variant="body2"
      color="text.secondary"
      sx={{ mt: 2 }}
    >
      {message}
    </Typography>
  </Box>
);

/**
 * 错误状态组件
 */
interface ErrorStateProps {
  title?: string;
  message?: string;
  onRetry?: () => void;
}

export const ErrorState: React.FC<ErrorStateProps> = ({
  title = '加载失败',
  message = '数据加载失败，请稍后重试',
  onRetry,
}) => (
  <EmptyState
    type="error"
    title={title}
    message={message}
    action={onRetry ? { label: '重试', onClick: onRetry } : undefined}
  />
);

/**
 * 离线状态组件
 */
interface OfflineStateProps {
  onRetry?: () => void;
}

export const OfflineState: React.FC<OfflineStateProps> = ({ onRetry }) => (
  <EmptyState
    type="offline"
    action={onRetry ? { label: '重试', onClick: onRetry } : undefined}
  />
);

/**
 * 无搜索结果组件
 */
interface NoResultsStateProps {
  query?: string;
  onClear?: () => void;
}

export const NoResultsState: React.FC<NoResultsStateProps> = ({ query, onClear }) => (
  <EmptyState
    type="search"
    message={query ? `未找到与 "${query}" 相关的结果` : '未找到匹配结果'}
    action={onClear ? { label: '清除筛选', onClick: onClear } : undefined}
  />
);

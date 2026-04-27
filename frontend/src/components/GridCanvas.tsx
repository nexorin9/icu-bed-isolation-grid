import React, { useRef, useEffect, useState, useCallback, useMemo, memo } from 'react';
import { Box, Tooltip } from '@mui/material';
import { useGrid } from '../context/GridContext';
import { useAlerts } from '../context/AlertContext';
import { useThemeContext } from '../theme';
import DropOverlay from './DropOverlay';
import type { Bed } from '../api/beds';
import type { Patient } from '../api/patients';

interface GridCanvasProps {
  onBedClick?: (bed: Bed) => void;
  cellSize?: number;
  minCellSize?: number;
  maxCellSize?: number;
  onPatientDropped?: (patient: Patient, bed: Bed) => void;
}

// 使用 React.memo 优化组件渲染
const GridCanvas: React.FC<GridCanvasProps> = memo(({
  onBedClick,
  cellSize = 80,
  minCellSize = 40,
  maxCellSize = 150,
  onPatientDropped,
}) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const { beds, config, loading, selectedBedId, selectBed } = useGrid();
  const { getConflictsByBed } = useAlerts();
  const { mode } = useThemeContext();

  const [scale, setScale] = useState(1);
  const [offset, setOffset] = useState({ x: 20, y: 20 });
  const [isDragging, setIsDragging] = useState(false);
  const [dragStart, setDragStart] = useState({ x: 0, y: 0 });
  const [hoveredBed, setHoveredBed] = useState<Bed | null>(null);

  // 使用 requestAnimationFrame 优化重绘
  const rafRef = useRef<number | null>(null);
  const needsRedraw = useRef(false);

  const actualCellSize = cellSize * scale;

  // 根据主题模式获取颜色
  const colors = useMemo(() => {
    const isDark = mode === 'dark';
    return {
      background: isDark ? '#121212' : '#f5f5f5',
      text: isDark ? '#ffffff' : '#333333',
      textSecondary: isDark ? '#b0b0b0' : '#666666',
      gridLine: isDark ? '#333333' : '#e0e0e0',
      // 床位状态颜色
      status: {
        empty: { bg: isDark ? '#1b5e20' : '#e8f5e9', border: '#66bb6a' },
        occupied: { bg: isDark ? '#0d47a1' : '#bbdefb', border: '#64b5f6' },
        reserved: { bg: isDark ? '#e65100' : '#fff3e0', border: '#ffb74d' },
        cleaning: { bg: isDark ? '#4a148c' : '#f3e5f5', border: '#ba68c8' },
        maintenance: { bg: isDark ? '#424242' : '#fafafa', border: '#757575' },
        blocked: { bg: isDark ? '#b71c1c' : '#ffebee', border: '#ef5350' },
      },
      // 感染状态颜色
      infection: {
        none: '#66bb6a',
        suspected: '#ffb74d',
        confirmed: '#ef5350',
        cleared: '#64b5f6',
        colonized: '#ba68c8',
      },
      // 免疫状态颜色
      immune: {
        normal: '#66bb6a',
        suppressed: '#ffb74d',
        compromised: '#ef5350',
      },
      // 冲突颜色
      conflict: {
        high: { bg: 'rgba(239, 83, 80, 0.3)', border: '#ef5350' },
        medium: { bg: 'rgba(255, 183, 77, 0.3)', border: '#ffb74d' },
        low: { bg: 'rgba(100, 181, 246, 0.3)', border: '#64b5f6' },
      },
      // 选中/悬停颜色
      selected: isDark ? '#90caf9' : '#1976d2',
      hovered: isDark ? '#b0b0b0' : '#757575',
      // 面板背景
      panelBg: isDark ? 'rgba(30, 30, 30, 0.9)' : 'rgba(255, 255, 255, 0.9)',
    };
  }, [mode]);

  const getConflictSeverity = useCallback((bedId: string): 'high' | 'medium' | 'low' | null => {
    const bedConflicts = getConflictsByBed(bedId);
    if (bedConflicts.length === 0) return null;
    const severities = bedConflicts.map(c => c.severity);
    if (severities.includes('high')) return 'high';
    if (severities.includes('medium')) return 'medium';
    return 'low';
  }, [getConflictsByBed]);

  // 使用 requestAnimationFrame 优化的绘制函数
  const drawGrid = useCallback(() => {
    needsRedraw.current = true;
    if (rafRef.current) {
      cancelAnimationFrame(rafRef.current);
    }
    rafRef.current = requestAnimationFrame(() => {
      performDraw();
      needsRedraw.current = false;
    });
  }, [beds, config, offset, actualCellSize, selectedBedId, hoveredBed, getConflictSeverity, colors]);

  const performDraw = useCallback(() => {
    const canvas = canvasRef.current;
    const container = containerRef.current;
    if (!canvas || !container) return;

    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const dpr = window.devicePixelRatio || 1;
    const rect = container.getBoundingClientRect();

    canvas.width = rect.width * dpr;
    canvas.height = rect.height * dpr;
    canvas.style.width = `${rect.width}px`;
    canvas.style.height = `${rect.height}px`;

    ctx.scale(dpr, dpr);
    ctx.clearRect(0, 0, rect.width, rect.height);

    // 背景
    ctx.fillStyle = colors.background;
    ctx.fillRect(0, 0, rect.width, rect.height);

    // 使用离屏渲染优化大量床位
    beds.forEach(bed => {
      const x = offset.x + bed.col * actualCellSize;
      const y = offset.y + bed.row * actualCellSize;

      // 跳过视口外的床位（视口裁剪）
      if (x + actualCellSize < 0 || x > rect.width ||
          y + actualCellSize < 0 || y > rect.height) {
        return;
      }

      const isSelected = bed.id === selectedBedId;
      const isHovered = hoveredBed?.id === bed.id;
      const conflictSeverity = getConflictSeverity(bed.id);

      // 床位背景
      const statusColor = colors.status[bed.status] || colors.status.empty;
      ctx.fillStyle = statusColor.bg;
      ctx.fillRect(x, y, actualCellSize, actualCellSize);

      // 冲突高亮
      if (conflictSeverity) {
        ctx.fillStyle = colors.conflict[conflictSeverity].bg;
        ctx.fillRect(x, y, actualCellSize, actualCellSize);
      }

      // 边框
      ctx.strokeStyle = isSelected ? colors.selected :
                         isHovered ? colors.hovered :
                         statusColor.border;
      ctx.lineWidth = isSelected ? 3 : isHovered ? 2 : 1;
      ctx.strokeRect(x, y, actualCellSize, actualCellSize);

      // 冲突虚线边框
      if (conflictSeverity) {
        ctx.strokeStyle = colors.conflict[conflictSeverity].border;
        ctx.lineWidth = 3;
        ctx.setLineDash([5, 3]);
        ctx.strokeRect(x + 2, y + 2, actualCellSize - 4, actualCellSize - 4);
        ctx.setLineDash([]);
      }

      // 床位 ID
      ctx.fillStyle = colors.text;
      ctx.font = `bold ${Math.max(12, actualCellSize * 0.15)}px Arial`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(bed.id, x + actualCellSize / 2, y + actualCellSize * 0.2);

      // 患者信息
      if (bed.patient) {
        const patientName = bed.patient.name.charAt(0);
        ctx.font = `bold ${Math.max(14, actualCellSize * 0.2)}px Arial`;
        ctx.fillText(patientName, x + actualCellSize / 2, y + actualCellSize * 0.45);

        // 感染状态指示器
        const infectionColor = colors.infection[bed.patient.infection_status] || colors.infection.none;
        ctx.beginPath();
        ctx.arc(x + actualCellSize * 0.25, y + actualCellSize * 0.7, actualCellSize * 0.08, 0, Math.PI * 2);
        ctx.fillStyle = infectionColor;
        ctx.fill();

        // 免疫状态指示器
        const immuneColor = colors.immune[bed.patient.immune_status] || colors.immune.normal;
        ctx.beginPath();
        ctx.arc(x + actualCellSize * 0.75, y + actualCellSize * 0.7, actualCellSize * 0.08, 0, Math.PI * 2);
        ctx.fillStyle = immuneColor;
        ctx.fill();
      }

      // 封锁/维护标记
      if (bed.status === 'blocked' || bed.status === 'maintenance') {
        ctx.strokeStyle = colors.textSecondary;
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.moveTo(x + actualCellSize * 0.3, y + actualCellSize * 0.3);
        ctx.lineTo(x + actualCellSize * 0.7, y + actualCellSize * 0.7);
        ctx.moveTo(x + actualCellSize * 0.7, y + actualCellSize * 0.3);
        ctx.lineTo(x + actualCellSize * 0.3, y + actualCellSize * 0.7);
        ctx.stroke();
      }
    });

    // 网格线
    ctx.strokeStyle = colors.gridLine;
    ctx.lineWidth = 1;
    for (let row = 0; row <= config.rows; row++) {
      ctx.beginPath();
      ctx.moveTo(offset.x, offset.y + row * actualCellSize);
      ctx.lineTo(offset.x + config.cols * actualCellSize, offset.y + row * actualCellSize);
      ctx.stroke();
    }
    for (let col = 0; col <= config.cols; col++) {
      ctx.beginPath();
      ctx.moveTo(offset.x + col * actualCellSize, offset.y);
      ctx.lineTo(offset.x + col * actualCellSize, offset.y + config.rows * actualCellSize);
      ctx.stroke();
    }
  }, [beds, config, offset, actualCellSize, selectedBedId, hoveredBed, getConflictSeverity, colors]);

  useEffect(() => {
    drawGrid();
    return () => {
      if (rafRef.current) {
        cancelAnimationFrame(rafRef.current);
      }
    };
  }, [drawGrid]);

  useEffect(() => {
    const handleResize = () => drawGrid();
    window.addEventListener('resize', handleResize);
    return () => window.removeEventListener('resize', handleResize);
  }, [drawGrid]);

  // 快捷键事件监听
  useEffect(() => {
    const handleZoomIn = () => {
      const newScale = Math.min(maxCellSize / cellSize, scale + 0.1);
      setScale(newScale);
    };

    const handleZoomOut = () => {
      const newScale = Math.max(minCellSize / cellSize, scale - 0.1);
      setScale(newScale);
    };

    const handleResetView = () => {
      setScale(1);
      setOffset({ x: 20, y: 20 });
    };

    window.addEventListener('grid-zoom-in', handleZoomIn);
    window.addEventListener('grid-zoom-out', handleZoomOut);
    window.addEventListener('grid-reset-view', handleResetView);

    return () => {
      window.removeEventListener('grid-zoom-in', handleZoomIn);
      window.removeEventListener('grid-zoom-out', handleZoomOut);
      window.removeEventListener('grid-reset-view', handleResetView);
    };
  }, [scale, cellSize, minCellSize, maxCellSize]);

  const getBedAtPosition = useCallback((clientX: number, clientY: number): Bed | null => {
    const canvas = canvasRef.current;
    if (!canvas) return null;

    const rect = canvas.getBoundingClientRect();
    const x = clientX - rect.left;
    const y = clientY - rect.top;

    const col = Math.floor((x - offset.x) / actualCellSize);
    const row = Math.floor((y - offset.y) / actualCellSize);

    if (row < 0 || row >= config.rows || col < 0 || col >= config.cols) {
      return null;
    }

    return beds.find(b => b.row === row && b.col === col) || null;
  }, [beds, config, offset, actualCellSize]);

  const handleMouseDown = (e: React.MouseEvent) => {
    if (e.button === 1 || e.button === 2) {
      setIsDragging(true);
      setDragStart({ x: e.clientX - offset.x, y: e.clientY - offset.y });
      e.preventDefault();
    }
  };

  const handleMouseMove = (e: React.MouseEvent) => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    if (isDragging) {
      setOffset({
        x: e.clientX - dragStart.x,
        y: e.clientY - dragStart.y,
      });
    } else {
      const bed = getBedAtPosition(e.clientX, e.clientY);
      setHoveredBed(bed);
      canvas.style.cursor = bed ? 'pointer' : 'default';
    }
  };

  const handleMouseUp = (e: React.MouseEvent) => {
    if (isDragging) {
      setIsDragging(false);
      return;
    }

    const bed = getBedAtPosition(e.clientX, e.clientY);
    if (bed) {
      selectBed(bed.id);
      onBedClick?.(bed);
    }
  };

  const handleMouseLeave = () => {
    setHoveredBed(null);
    setIsDragging(false);
  };

  const handleWheel = (e: React.WheelEvent) => {
    e.preventDefault();
    const delta = e.deltaY > 0 ? -0.1 : 0.1;
    const newScale = Math.max(minCellSize / cellSize, Math.min(maxCellSize / cellSize, scale + delta));

    const canvas = canvasRef.current;
    if (!canvas) return;

    const rect = canvas.getBoundingClientRect();
    const mouseX = e.clientX - rect.left;
    const mouseY = e.clientY - rect.top;

    const scaleRatio = newScale / scale;
    setOffset({
      x: mouseX - (mouseX - offset.x) * scaleRatio,
      y: mouseY - (mouseY - offset.y) * scaleRatio,
    });

    setScale(newScale);
  };

  const handleContextMenu = (e: React.MouseEvent) => {
    e.preventDefault();
  };

  const getTooltipContent = (bed: Bed): string => {
    let content = `${bed.id} - ${bed.status}`;
    if (bed.patient) {
      content += `\n患者: ${bed.patient.name}`;
      content += `\n感染状态: ${bed.patient.infection_status}`;
      content += `\n免疫状态: ${bed.patient.immune_status}`;
    }
    const bedConflicts = getConflictsByBed(bed.id);
    if (bedConflicts.length > 0) {
      content += `\n冲突: ${bedConflicts.length} 个`;
    }
    return content;
  };

  if (loading) {
    return (
      <Box
        sx={{
          width: '100%',
          height: '100%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          bgcolor: colors.background,
          color: colors.text,
        }}
      >
        加载中...
      </Box>
    );
  }

  return (
    <Box
      ref={containerRef}
      sx={{
        width: '100%',
        height: '100%',
        position: 'relative',
        overflow: 'hidden',
        bgcolor: colors.background,
      }}
    >
      <Tooltip
        title={hoveredBed ? getTooltipContent(hoveredBed) : ''}
        open={!!hoveredBed}
        placement="top"
        arrow
      >
        <canvas
          ref={canvasRef}
          onMouseDown={handleMouseDown}
          onMouseMove={handleMouseMove}
          onMouseUp={handleMouseUp}
          onMouseLeave={handleMouseLeave}
          onWheel={handleWheel}
          onContextMenu={handleContextMenu}
          style={{
            display: 'block',
            width: '100%',
            height: '100%',
          }}
        />
      </Tooltip>

      <DropOverlay
        cellSize={cellSize}
        scale={scale}
        offset={offset}
        onPatientDropped={onPatientDropped}
      />

      {/* 缩放比例 */}
      <Box
        sx={{
          position: 'absolute',
          bottom: 16,
          right: 16,
          display: 'flex',
          gap: 1,
          bgcolor: colors.panelBg,
          p: 1,
          borderRadius: 1,
          boxShadow: 1,
          color: colors.textSecondary,
        }}
      >
        <Box sx={{ fontSize: 12 }}>
          缩放: {Math.round(scale * 100)}%
        </Box>
      </Box>

      {/* 图例 */}
      <Box
        sx={{
          position: 'absolute',
          top: 16,
          left: 16,
          display: 'flex',
          flexDirection: 'column',
          gap: 0.5,
          bgcolor: colors.panelBg,
          p: 1,
          borderRadius: 1,
          boxShadow: 1,
          fontSize: 11,
          color: colors.text,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
          <Box sx={{ width: 12, height: 12, bgcolor: colors.status.empty.bg, border: `1px solid ${colors.status.empty.border}` }} />
          <span>空床位</span>
        </Box>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
          <Box sx={{ width: 12, height: 12, bgcolor: colors.status.occupied.bg, border: `1px solid ${colors.status.occupied.border}` }} />
          <span>已占用</span>
        </Box>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
          <Box sx={{ width: 12, height: 12, bgcolor: colors.status.reserved.bg, border: `1px solid ${colors.status.reserved.border}` }} />
          <span>预留</span>
        </Box>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
          <Box sx={{ width: 12, height: 12, bgcolor: colors.status.cleaning.bg, border: `1px solid ${colors.status.cleaning.border}` }} />
          <span>清洁中</span>
        </Box>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
          <Box sx={{ width: 12, height: 12, bgcolor: colors.status.blocked.bg, border: `1px solid ${colors.status.blocked.border}` }} />
          <span>已封锁</span>
        </Box>
        <Box sx={{ mt: 1, borderTop: `1px solid ${colors.gridLine}`, pt: 0.5 }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
            <Box sx={{ width: 12, height: 12, border: '2px dashed #ef5350', bgcolor: 'rgba(239, 83, 80, 0.3)' }} />
            <span>高风险冲突</span>
          </Box>
        </Box>
      </Box>

      {/* 提示 */}
      <Box
        sx={{
          position: 'absolute',
          bottom: 16,
          left: 16,
          bgcolor: colors.panelBg,
          p: 1,
          borderRadius: 1,
          boxShadow: 1,
          fontSize: 11,
          color: colors.textSecondary,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
          <span>拖拽未分配患者到空床位进行分配</span>
        </Box>
      </Box>
    </Box>
  );
});

GridCanvas.displayName = 'GridCanvas';

export default GridCanvas;

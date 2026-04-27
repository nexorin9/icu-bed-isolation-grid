import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';

// Define mock functions at top level
const mockSelectBed = vi.fn();
const mockGetConflictsByBed = vi.fn(() => []);

// Mock dependencies at top level
vi.mock('../context/GridContext', () => ({
  useGrid: () => ({
    beds: [
      { id: 'A01', row: 0, col: 0, status: 'empty' },
      { id: 'A02', row: 0, col: 1, status: 'occupied', patient: { name: '张三', infection_status: 'confirmed', immune_status: 'normal' } },
    ],
    config: { rows: 2, cols: 2 },
    loading: false,
    selectedBedId: null,
    selectBed: mockSelectBed,
  }),
}));

vi.mock('../context/AlertContext', () => ({
  useAlerts: () => ({
    getConflictsByBed: mockGetConflictsByBed,
  }),
}));

vi.mock('../theme', () => ({
  useThemeContext: () => ({ mode: 'light' }),
}));

vi.mock('./DropOverlay', () => ({
  default: () => null,
}));

describe('GridCanvas', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should render canvas element', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    const { container } = render(<GridCanvas />);

    const canvas = container.querySelector('canvas');
    expect(canvas).toBeInTheDocument();
  });

  it('should display legend panel', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    render(<GridCanvas />);

    expect(screen.getByText('空床位')).toBeInTheDocument();
    expect(screen.getByText('已占用')).toBeInTheDocument();
    expect(screen.getByText('预留')).toBeInTheDocument();
    expect(screen.getByText('清洁中')).toBeInTheDocument();
    expect(screen.getByText('已封锁')).toBeInTheDocument();
    expect(screen.getByText('高风险冲突')).toBeInTheDocument();
  });

  it('should display zoom indicator', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    render(<GridCanvas />);

    expect(screen.getByText(/缩放:/)).toBeInTheDocument();
  });

  it('should display drag hint', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    render(<GridCanvas />);

    expect(screen.getByText('拖拽未分配患者到空床位进行分配')).toBeInTheDocument();
  });

  it('should render with custom cellSize', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    const { container } = render(<GridCanvas cellSize={100} />);

    const canvas = container.querySelector('canvas');
    expect(canvas).toBeInTheDocument();
  });

  it('should render with custom min/max cellSize', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    const { container } = render(<GridCanvas minCellSize={30} maxCellSize={200} />);

    const canvas = container.querySelector('canvas');
    expect(canvas).toBeInTheDocument();
  });

  it('should render zoom indicator at 100%', async () => {
    const { default: GridCanvas } = await import('./GridCanvas');
    render(<GridCanvas />);

    // Check for the zoom text which contains "缩放: 100%"
    expect(screen.getByText(/缩放: 100%/)).toBeInTheDocument();
  });
});

// Separate describe block for loading state
describe('GridCanvas - loading state', () => {
  it('should show loading state when loading is true', async () => {
    vi.doMock('../context/GridContext', () => ({
      useGrid: () => ({
        beds: [],
        config: { rows: 2, cols: 2 },
        loading: true,
        selectedBedId: null,
        selectBed: vi.fn(),
      }),
    }));

    vi.resetModules();
    const { default: GridCanvas } = await import('./GridCanvas');
    render(<GridCanvas />);

    expect(screen.getByText('加载中...')).toBeInTheDocument();
  });
});

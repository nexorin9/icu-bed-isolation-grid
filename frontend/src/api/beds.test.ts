import { describe, it, expect, vi, beforeEach } from 'vitest';

// Mock the apiClient at top level
const mockGet = vi.fn();
const mockPost = vi.fn();
const mockDelete = vi.fn();

vi.mock('./client', () => ({
  default: {
    get: mockGet,
    post: mockPost,
    delete: mockDelete,
  },
}));

describe('Beds API', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('getAll', () => {
    it('should fetch all beds', async () => {
      const mockBeds = [
        { id: 'A01', row: 0, col: 0, status: 'empty' },
        { id: 'A02', row: 0, col: 1, status: 'occupied' },
      ];
      mockGet.mockResolvedValueOnce({
        data: { data: mockBeds, count: 2 },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.getAll();

      expect(mockGet).toHaveBeenCalledWith('/beds');
      expect(result).toEqual(mockBeds);
    });

    it('should return empty array when no data', async () => {
      mockGet.mockResolvedValueOnce({
        data: {},
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.getAll();

      expect(result).toEqual([]);
    });

    it('should return empty array when data.data is null', async () => {
      mockGet.mockResolvedValueOnce({
        data: { data: null },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.getAll();

      expect(result).toEqual([]);
    });
  });

  describe('getById', () => {
    it('should fetch a single bed by id', async () => {
      const mockBed = { id: 'A01', row: 0, col: 0, status: 'empty' };
      mockGet.mockResolvedValueOnce({
        data: { data: mockBed },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.getById('A01');

      expect(mockGet).toHaveBeenCalledWith('/beds/A01');
      expect(result).toEqual(mockBed);
    });

    it('should fetch bed with patient info', async () => {
      const mockBed = {
        id: 'A01',
        row: 0,
        col: 0,
        status: 'occupied',
        patient_id: 'P001',
        patient: { id: 'P001', name: '张三', infection_status: 'confirmed', immune_status: 'normal' },
      };
      mockGet.mockResolvedValueOnce({
        data: { data: mockBed },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.getById('A01');

      expect(result).toEqual(mockBed);
      expect(result.patient).toBeDefined();
      expect(result.patient?.name).toBe('张三');
    });
  });

  describe('assignPatient', () => {
    it('should assign a patient to a bed', async () => {
      const mockBed = { id: 'A01', row: 0, col: 0, status: 'occupied', patient_id: 'P001' };
      const mockPatient = { id: 'P001', name: '张三' };
      mockPost.mockResolvedValueOnce({
        data: { data: { bed: mockBed, patient: mockPatient } },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.assignPatient('A01', 'P001');

      expect(mockPost).toHaveBeenCalledWith('/beds/A01/patient', { patientId: 'P001' });
      expect(result).toEqual(mockBed);
    });

    it('should handle assignment with infection status', async () => {
      const mockBed = { id: 'A01', row: 0, col: 0, status: 'occupied', patient_id: 'P001' };
      const mockPatient = {
        id: 'P001',
        name: '张三',
        infection_status: 'confirmed',
        infection_types: ['MRSA'],
        immune_status: 'suppressed',
      };
      mockPost.mockResolvedValueOnce({
        data: { data: { bed: mockBed, patient: mockPatient } },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.assignPatient('A01', 'P001');

      expect(result.patient_id).toBe('P001');
    });
  });

  describe('removePatient', () => {
    it('should remove a patient from a bed', async () => {
      const mockBed = { id: 'A01', row: 0, col: 0, status: 'empty' };
      mockDelete.mockResolvedValueOnce({
        data: { data: { bed: mockBed } },
      });

      const { bedsApi } = await import('./beds');
      const result = await bedsApi.removePatient('A01');

      expect(mockDelete).toHaveBeenCalledWith('/beds/A01/patient');
      expect(result).toEqual(mockBed);
      expect(result.status).toBe('empty');
    });
  });
});

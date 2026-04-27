import { useState, useCallback } from 'react';
import { Box } from '@mui/material';
import GridCanvas from '../components/GridCanvas';
import BedDetailPanel from '../components/BedDetailPanel';
import AlertNotification from '../components/AlertNotification';
import type { Bed } from '../api/beds';
import type { Patient } from '../api/patients';

function GridPage() {
  const [selectedBed, setSelectedBed] = useState<Bed | null>(null);

  const handleBedClick = useCallback((bed: Bed) => {
    setSelectedBed(bed);
  }, []);

  const handlePatientDropped = useCallback((patient: Patient, bed: Bed) => {
    console.log(`Patient ${patient.name} dropped on bed ${bed.id}`);
    setSelectedBed(bed);
  }, []);

  return (
    <Box sx={{ height: '100%', position: 'relative' }}>
      <GridCanvas onBedClick={handleBedClick} onPatientDropped={handlePatientDropped} />
      <AlertNotification showSnackbar={true} maxVisible={3} />
      {selectedBed && (
        <Box sx={{ p: 2 }}>
          <BedDetailPanel bed={selectedBed} onClose={() => setSelectedBed(null)} />
        </Box>
      )}
    </Box>
  );
}

export default GridPage;

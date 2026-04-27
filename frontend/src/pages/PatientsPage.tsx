import { Box } from '@mui/material';
import PatientPanel from '../components/PatientPanel';

function PatientsPage() {
  return (
    <Box sx={{ height: '100%', p: 2 }}>
      <PatientPanel />
    </Box>
  );
}

export default PatientsPage;

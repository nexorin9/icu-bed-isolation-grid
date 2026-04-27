import { useState, useCallback } from 'react';
import { Box } from '@mui/material';
import ScenarioSelector from '../components/ScenarioSelector';
import TrainingScore from '../components/TrainingScore';
import type { Scenario } from '../api/simulation';

function TrainingPage() {
  const [currentScenario, setCurrentScenario] = useState<Scenario | null>(null);
  const [isSimulationMode, setIsSimulationMode] = useState(false);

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

  return (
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
  );
}

export default TrainingPage;

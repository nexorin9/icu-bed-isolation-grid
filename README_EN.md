# ICU Bed Isolation Grid

Present ICU beds in a tactical grid format, with real-time calculation of isolation constraints (e.g., immunosuppressed patients cannot be placed near MRSA patients), marking danger zones. Can serve as both a daily management tool and training aid.

**Core Feature**: Pure rule engine, no LLM dependency, deterministic calculation, suitable for actual hospital deployment.

## Features

### Core Functions

- **Tactical Grid Visualization**: Display ICU beds in a chessboard-style grid, intuitively showing bed layout
- **Isolation Constraint Calculation**: Real-time detection of isolation rule conflicts, such as distance constraints between infected and immunosuppressed patients
- **Danger Zone Marking**: Automatically mark high-risk areas, with red borders indicating constraint conflicts
- **Real-time Alert Notification**: Instant push notification when constraint conflicts occur

### Isolation Rules

The system has 8 built-in common isolation rules:

| Rule | Type | Description |
|------|------|-------------|
| MRSA Distance Constraint | distance | No immunosuppressed patients within 2 cells of MRSA patients |
| VRE Distance Constraint | distance | No immunodeficient patients within 2 cells of VRE patients |
| CRE Adjacency Constraint | adjacency | CRE patients cannot be adjacent to infected patients |
| C. difficile Exclusive Constraint | exclusive | No patients within 1 cell of C. difficile patients |
| Multi-drug Resistant Distance Constraint | distance | No immunosuppressed patients within 1 cell of multi-drug resistant patients |
| Suspected Infection Adjacency Constraint | adjacency | Suspected infected patients cannot be adjacent to confirmed infected patients |
| ESBL Distance Constraint | distance | No immunosuppressed patients within 1 cell of ESBL patients |
| Infection Colonization Adjacency Constraint | adjacency | Infected/colonized patients cannot be adjacent to immunodeficient patients |

### Training Mode

- **Preset Scenarios**: Three difficulty levels - Basic, Intermediate, Advanced
- **Scoring System**: +5 points for correct placement, -10 points per conflict generated
- **Grade Rating**: Five grades - A/B/C/D/F
- **Real-time Feedback**: Instant display of constraint detection results after operations
- **Scenario Reset**: Restart practice at any time

### Auxiliary Functions

- **Drag and Drop Assignment**: Drag patients to target beds, automatic conflict detection
- **Data Export**: Support JSON, CSV, PDF formats
- **Operation Log**: Record all operations for traceability
- **Dark/Light Theme**: One-click switch
- **Responsive Layout**: Adapted for desktop, tablet, and mobile

## Technical Architecture

### Backend (Golang)

- **Framework**: Gin Web Framework
- **Database**: SQLite (pure Go implementation, no CGO dependency)
- **Real-time Push**: WebSocket
- **Rule Engine**: Pure rule calculation, no LLM dependency

### Frontend (React + TypeScript)

- **Build Tool**: Vite
- **UI Component Library**: Material-UI v6
- **Grid Rendering**: Canvas 2D
- **Drag Interaction**: React DnD

### Test Coverage

- Backend Tests: 54 test cases
- Frontend Tests: 19 test cases
- Integration Tests: 41 sub-tests

## Installation

### Requirements
- Go 1.21+
- Node.js 18+
- npm 9+

### Backend Installation

```bash
cd backend
go mod download
go run cmd/server/main.go
```

Backend service runs at `http://localhost:8080` by default

### Frontend Installation

```bash
cd frontend
npm install
npm run dev
```

Frontend service runs at `http://localhost:5173` by default

### Docker Deployment

#### Production Deployment

```bash
# Build and start all services
docker-compose up -d

# View service status
docker-compose ps

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

After services start:
- Frontend access: `http://localhost`
- Backend API: `http://localhost:8080`

#### Development Deployment

```bash
# Start with development config (supports hot reload)
docker-compose -f docker-compose.dev.yml up -d

# View frontend logs
docker-compose -f docker-compose.dev.yml logs -f frontend

# Stop development environment
docker-compose -f docker-compose.dev.yml down
```

Development environment features:
- Backend supports config file hot reload
- Frontend supports code hot reload
- Frontend dev server: `http://localhost:5173`

#### Docker Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8080 | Backend service port |
| HOST | 0.0.0.0 | Backend service listen address |
| GRID_ROWS | 6 | Grid rows |
| GRID_COLS | 8 | Grid columns |
| LOG_LEVEL | info | Log level |

## Usage

### Daily Management
1. Open the main interface to view current ICU bed grid
2. Click on a bed to view details, can assign or remove patients
3. System automatically detects constraint conflicts, red borders mark danger zones
4. Alert messages display in real-time in the top right corner

### Training Mode
1. Switch to "Training Mode" page
2. Select a preset scenario, click "Load Scenario"
3. Based on scenario objectives, reasonably assign patients to beds
4. View score and operation feedback after completion

### Rule Configuration
1. Enter "Settings" page
2. View, add, edit isolation rules
3. Can enable/disable specific rules
4. Rule changes take effect immediately

## Project Structure

```
icu-bed-isolation-grid/
├── backend/                 # Go backend
│   ├── cmd/server/          # Server entry
│   ├── internal/
│   │   ├── config/          # Configuration management
│   │   ├── database/        # Database
│   │   ├── handlers/        # API handlers
│   │   ├── models/          # Data models
│   │   └── services/        # Business logic
│   └── data/                # Data files
├── frontend/                # React frontend
│   ├── src/
│   │   ├── api/             # API client
│   │   ├── components/      # UI components
│   │   ├── context/         # State management
│   │   ├── hooks/           # Custom Hooks
│   │   ├── locales/         # Internationalization
│   │   ├── pages/           # Page components
│   │   ├── theme/           # Theme configuration
│   │   └── utils/           # Utility functions
│   └── public/              # Static assets
├── docs/                    # Documentation
└── data/                    # Sample data
```

## API Endpoints

### Bed Management
- `GET /api/beds` - Get all beds
- `GET /api/beds/:id` - Get single bed
- `POST /api/beds/:id/patient` - Assign patient to bed
- `DELETE /api/beds/:id/patient` - Remove patient from bed

### Patient Management
- `GET /api/patients` - Get all patients
- `GET /api/patients/:id` - Get single patient
- `POST /api/patients` - Create patient
- `PUT /api/patients/:id` - Update patient info

### Rule Management
- `GET /api/rules` - Get all rules
- `POST /api/rules` - Create rule
- `PUT /api/rules/:id` - Update rule

### Conflict Detection
- `GET /api/conflicts` - Get all current conflicts
- `GET /api/alerts` - Get alert list

### Grid Configuration
- `GET /api/grid` - Get grid state
- `POST /api/grid/init` - Initialize grid

## Development Guide

### Backend Development
```bash
cd backend
# Run tests
go test ./...
# Code linting
golangci-lint run
```

### Frontend Development
```bash
cd frontend
# Run tests
npm test
# Code linting
npm run lint
# Build
npm run build
```

## Documentation

See `docs/` directory for detailed documentation:

- [Installation Guide](docs/INSTALLATION.md): Requirements, installation steps, Docker deployment
- [User Guide](docs/USER_GUIDE.md): Interface operations, feature usage, training mode
- [API Documentation](docs/API.md): REST API detailed specification
- [Isolation Rules Configuration](docs/RULES.md): Rule types, parameter descriptions, custom rules

## License

MIT License

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |

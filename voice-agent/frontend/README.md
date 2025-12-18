# Voice Agent Frontend

Standalone React application for the Voice Agent system.

## Quick Start

```bash
# Install dependencies
npm install

# Start development server
npm start
```

The app will open at http://localhost:3000

## Default Password

```
voiceagent2024
```

## Available Scripts

- `npm start` - Start development server
- `npm build` - Build for production
- `npm test` - Run tests

## Environment

Make sure the backend is running at http://localhost:27284

Configure the backend URL in `src/api/voiceAgentRpc.ts` if needed.

## Pages

1. `/access` - Password protection (entry point)
2. `/register` - User registration
3. `/voice-agent` - Activation page
4. `/ai-agent-subscription` - Subscription
5. `/create-agent` - Create agent
6. `/voice-agent-main` - Dashboard
7. `/call-history/:callId` - Call details
8. `/agent-settings` - Settings
9. `/user-profile` - User profile

## Documentation

See parent directory for complete documentation:

- `../END_TO_END_TESTING_GUIDE.md` - Complete testing guide
- `../FRONTEND_README.md` - Frontend documentation
- `../START_HERE.md` - Main guide

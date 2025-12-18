# 🚀 Start Voice Agent Frontend

Complete standalone React app - run directly from this directory!

---

## ⚡ Quick Start

```bash
# 1. Install dependencies (first time only)
npm install

# 2. Start the app
npm start
```

The app will open at: **http://localhost:3000**

---

## 📋 What Happens

```bash
npm start
```

This will:

1. ✅ Start React development server
2. ✅ Enable hot reload
3. ✅ Open browser automatically
4. ✅ Watch for file changes
5. ✅ Show compilation errors in terminal

---

## 🎯 Testing the Frontend

### 1. Visit the App

```
http://localhost:3000
```

You should see the **password protection page**.

### 2. Enter Password

```
voiceagent2024
```

You'll be redirected to the **registration page**.

### 3. Navigate Pages

- `/voice-agent` - Activation page
- `/voice-agent-main` - Dashboard
- `/create-agent` - Create agent
- `/call-history/:id` - Call details
- `/agent-settings` - Settings
- `/user-profile` - User profile

---

## ⚙️ Configuration

### Backend URL

The frontend connects to: `http://localhost:27284`

To change, edit `src/api/voiceAgentRpc.ts`:

```typescript
const baseURL = 'http://localhost:27284'; // Change if needed
```

Or create `.env` file:

```bash
REACT_APP_API_URL=http://localhost:8080
```

### Password

Default: `voiceagent2024`

To change, edit `src/pages/PasswordProtection.tsx`:

```typescript
const DEMO_PASSWORD = 'your_new_password';
```

Or in `.env`:

```bash
REACT_APP_DEMO_PASSWORD=your_new_password
```

---

## 📦 Available Commands

```bash
# Start development server (port 3000)
npm start

# Build for production
npm run build

# Run tests
npm test

# Start on different port
PORT=3001 npm start
```

---

## ✅ Prerequisites

### Make Sure Backend is Running

```bash
# In another terminal
cd /Users/jessicashen/Desktop/CSC301/ce/sf1
source voice-agent/backend/voice-agent-dev.env.sh
bazel run //voice-agent/backend/cmd/server:server
```

Backend should be at: http://localhost:27284

### Check Backend is Live

Visit: http://localhost:27284/rpcz

Try: `{"method": "ping", "params": {}}`

---

## 🆘 Troubleshooting

### npm install fails

```bash
# Clear cache
npm cache clean --force
npm install
```

### Port 3000 already in use

```bash
# Use different port
PORT=3001 npm start
```

### Compilation errors

```bash
# Clean and reinstall
rm -rf node_modules package-lock.json
npm install
npm start
```

### Pages not loading

- Check browser console (F12) for errors
- Verify all files in `src/pages/` directory
- Check import paths in `App.tsx`

### API calls failing

- Check backend is running: http://localhost:27284/rpcz
- Check browser console for CORS errors
- Verify baseURL in `src/api/voiceAgentRpc.ts`

### Styles not working

```bash
# Reinstall Tailwind
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
npm start
```

---

## 📁 Directory Structure

```
frontend/
├── package.json              # Dependencies & scripts
├── tsconfig.json            # TypeScript config
├── tailwind.config.js       # Tailwind CSS
├── postcss.config.js        # PostCSS
├── .gitignore               # Git ignore
├── README.md                # This guide
│
├── public/
│   └── index.html           # HTML template
│
└── src/
    ├── index.tsx            # Entry point ⭐
    ├── index.css            # Global styles (Tailwind)
    ├── App.tsx              # Main routing
    ├── App.css              # App styles
    │
    ├── components/
    │   └── ProtectedAccess.tsx
    │
    ├── pages/               # 10 pages
    │   ├── PasswordProtection.tsx
    │   ├── Register.tsx
    │   ├── UserProfile.tsx
    │   ├── VoiceAgentIndex.tsx
    │   ├── AIAgentSubscription.tsx
    │   ├── AIAgentProSubscription.tsx
    │   ├── CreateAgent.tsx
    │   ├── VoiceAgentMain.tsx
    │   ├── CallHistory.tsx
    │   └── AgentSettings.tsx
    │
    └── api/
        ├── voiceAgentRpc.ts  # RPC client
        └── axiosInstance.ts  # Axios config
```

---

## ✨ Features

- ✅ **Password Protection** - Secure demo access
- ✅ **10 Pages** - Complete voice agent UI
- ✅ **Tailwind CSS** - Modern, responsive design
- ✅ **TypeScript** - Type safety
- ✅ **Hot Reload** - Instant updates during development
- ✅ **React Router** - Client-side routing
- ✅ **Axios** - API client for backend
- ✅ **Standalone** - No dashboard dependencies

---

## 🎉 You're Ready!

Start your frontend with:

```bash
cd /Users/jessicashen/Desktop/CSC301/ce/sf1/voice-agent/frontend
npm install
npm start
```

Then visit: **http://localhost:3000** 🚀

---

**Password:** `voiceagent2024`

**Backend:** Make sure it's running at http://localhost:27284

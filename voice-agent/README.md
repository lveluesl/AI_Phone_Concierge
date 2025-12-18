# Consumer AI Phone Concierge - Fantastic Seven

## Partner Intro

- Partner: Ralph Maamari, the founder and CEO of Savi Finance
- Email: ralph@cheapreats.com
- Savi Finance is a fast-growing financial technology company that simplifies money management and helps people reduce financial stress by aligning money management with personal goals and intentions. The app provides just-in-time financial guidance, regional spending insights, and goal-based planning instead of overwhelming users with generic budgeting tools. Here is what Savi Finance says about themselves, “We’re not just trying to be another budgeting app or another app that… gives you tools to plan and budget… We’re trying to be an app that solves financial stress completely and also focuses on your actual intention as a human being.”

## Description about the project

Our project is an AI-powered phone concierge that helps consumers and small financial-service businesses save time on routine phone tasks. Today, businesses and individuals waste time on repetitive phone calls that don’t generate value. Instead of spending hours confirming balances, due dates, or business information, users get a dedicated phone number with a customizable AI voice agent. This agent can answer inbound calls, make outbound calls to gather facts, and summarize the results into clear next steps. The value is simple: fewer missed calls, less time wasted, and clearer and more actionable information for both consumers and businesses, directly supporting Savi Finance’s mission to reduce financial stress.
​

## Key Features

- Dedicated Phone Number & Voice Agent:
  - Users can create their AI concierge agents with a agent name and an initial greeting.
  - Each user receives a phone number that routes directly to their agent.
- Inbound/Outbound Calling & Information Gathering:
  - The agent can answer inbound calls, provides information instantly.
  - Users can instruct the AI agent to make calls on their behalf by inputting phone number and instruction.
  - The agent saves the transcript and generates summary after each call.
- Customization & Settings:
  - Users can customize initial greeting.
  - Voice tone can be personalized to match the user’s brand or preference.
  - Users can copy the phone number.
  - Users can check billing history or export a CSV of the history.
  - Users can delete the agent.

### Future Features

- Calls can be escalated to human when needed.
- Users can receive email summary with key extractions after each call ended.
- Users can pre-set FAQs (i.e. working hours, company addresses, etc.) for agent to answer callers.

## Instructions

This section explains how an end user can access and use the AI Voice Agent web application. The platform enables users to subscribe to a plan, create an AI phone agent with a dedicated number, handle inbound/outbound calls, view transcripts or summaries, customize the agent, view billing histories and delete agents through the deployed website.

Access link: voiceagent-pink.vercel.app

### Declarations

1. Since we have deployed the project, we have a protection page to protect it from unauthorized person (access code: voiceagent2024).
2. User can login with email uses the test user (e2e-do-not-delete@financesavi.com with code: 123456) or the Quick Demo Login. Since our partner's email sending system has an issue "The sender email no-reply@mail.financesavi.com is not verified in AWS SES.", if you login using your own email, the verification code can be only found in terminal log instead of receiving an actual email.
3. Now the “Subscribe to PRO" and “Subscribe to Voice Agent” is connected to stripe. Use card number "4242 4242 4242 4242", any future expiration date and any other random info, you can test the payment.
4. Since we use our own trial Twillo account to activate number, each account can only register one number, so the agents created will all be routed to the one number. The latest agent created will handle the calls. Only verified caller can call or receive calls (To add verified caller: console of Twilio -> develop -> phone-numbers -> manage -> verified caller IDs). At the start of each call, press any number key to connect following the automatic message displayed. If upgrade it, each agent created can be assigned to distinct numbers and everyone can call or receive calls.
5. Once your agent is active and the number is assigned, call the assigned number from verified phone number. The AI Voice Agent will answer automatically with your custom greeting and voice. Initiate an outboun call from the web, the verified phone number will receive the call with the set instructions.
6. After the call ends, the transcript and summary will appear in corresponding Call History on the Dashboard.
7. When you deleted an active agent, the next most recent agent assigned the same phone number will become active.

### User Workflow

1. Access & Setup

   - Enter Access Password and click access demo (see Declarations 1).
   - Click Quick Demo Login or login with email (see Declarations 2).
   - Click "Get Your Agent Now" button. If you are not a PRO subscriber, you will be redirected to the subscription page for PRO.
   - Once payment is complete (see Declarations 3), you will be redirected to the subscription page for Voice Agent.
   - Once payment is complete (see Declarations 3), you will be redirected to the Create Your Voice Agent Page.

2. Create Agent

   - Enter an Agent Name and write an Initial Greeting.
   - Click “Create Agent.”
   - The phone number of this agent will pop up and you can copy it and click OK to finish setup.
   - You will be redirected to the Main Page.

3. Use the Main Page

   - Inbound Call History: Displays calls received by your AI agent, including the caller number, call time, duration, transcript, and summary. Click a call entry to open its Call History Page for details.
   - Outbound Call History: Lists calls your AI agent has made on your behalf. Each record shows the phone number, call time, duration, transcript, and summary. Click a call entry to open its Call History Page for details.
   - A icon button "User Profile" leading to the agent customizations and billing history.
   - A button "Create Agent" to create new agents.

4. Inbound/Outbound Calls

   - Once your agent is active and the number is assigned, call the assigned number from your verified phone number. Click any number key to connect (see Declarations 5). The AI Voice Agent will answer automatically with your custom greeting.
   - Initiate an outbound call by clicking the button “Initiate an Outbound Call” and inputting verified phone number and instructions. You will receive the phone call and click any number key to connect (see Declarations 5). The AI Voice Agent will call automatically with your instructions.
   - The agent responds intelligentl and saves both the transcript and AI-generated summary to the call history.
   - After the call ends, the record appears in your Call History on the Main Page.
   - In each call history detail, click "Generate Summary" to generate a summary of the call.

5. Managing Your Agent

   - Go to the User Profile Page.
   - View the agents, copy the assigned phone number or delete the agent (see Declarations 9).
   - Edit your greeting or adjust voice tone.
   - Review billing history or export it as a CSV

### Simple Demo (Click to view)

[![Watch the video](https://img.youtube.com/vi/-TwzHpMBj4Q/maxresdefault.jpg)](https://www.youtube.com/watch?v=-TwzHpMBj4Q)

Complete demo link: https://youtu.be/Bx7d1dWSCL4

## Architecture

### Tech stack

Frontend:

- React
- React DOM
- TypeScript
- Axios
- JSON_RPC client

Backend:

- Go
- Bazel
- HTTP server
- MongoDB
- Twilio
- Deepgram
- ElevenLabs
- Rest

### Backend overview

![Backend design](images/backend.png)

### Inbound call

![Inbound call](images/inbound.png)

### Outbound call

![Outbound call](images/outbound.png)

## Development requirements

Repository of Development: https://github.com/cheapreats/ce

Main Working Folder: ce/sf1/voice-agent

Working Branch: WI-3606_AI_Phone_Concierge_CSC301

### System Requirements

Operating System:

- macOS (10.15+ recommended)
- Linux (Ubuntu 20.04+, Debian 11+, or similar)
- Windows (WSL2 recommended for development)

Minimum Hardware:

- CPU: 2+ cores
- RAM: 4GB minimum, 8GB recommended
- Disk: 10GB free space
- Network: Stable internet connection for API services

### Backend Requirements

Core Tools:

- Go 1.23.1 - Programming language
- Bazel (via Bazelisk) - Build system
  - Version managed automatically by Bazelisk based on `.bazelversion`
  - Install Bazelisk, not Bazel directly
- MongoDB - Database (local or remote connection)
  - Version 4.4+ recommended
  - Can use remote MongoDB instance

External Service API Keys:

- Twilio - Phone service (Account SID, Auth Token)
- Deepgram - Speech-to-text (API Key, Project ID)
- ElevenLabs - Text-to-speech (API Key, Voice ID)
- OpenRouter - LLM API (API Key)
- Stripe - Payment processing (Public Key, Secret Key, Webhook Secret)
- MongoDB - Database connection string

Optional but Recommended:

- ngrok - For local webhook testing
- Docker - For containerized deployments

### Frontend Requirements

Core Tools:

- Node.js 16.x or higher (18.x recommended)
- npm 7.x or higher (included with Node.js)
- Modern web browser (Chrome, Firefox, Safari, Edge)

## Start Guide

### 1. Install Bazelisk

macOS (Homebrew):

```bash
brew install bazelisk
```

Linux:

```bash
curl -L https://github.com/bazelbuild/bazelisk/releases/latest/download/bazelisk-linux-amd64 -o bazelisk
chmod +x bazelisk
sudo mv bazelisk /usr/local/bin/bazel
```

Windows (Chocolatey):

```powershell
choco install bazelisk
```

Verify installation:

```bash
bazel --version
```

### 2. Install Node.js and npm

macOS (Homebrew):

```bash
brew install node@18
```

Linux (Ubuntu/Debian):

```bash
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs
```

Windows:
Download and install from [nodejs.org](https://nodejs.org/)

Verify installation:

```bash
node --version  # Should be v16+ or v18+
npm --version   # Should be v7+
```

### 3. Obtain API Keys

Before running the application, you'll need API keys from these services.:

1. Twilio - [twilio.com](https://www.twilio.com)

   - Account SID
   - Auth Token
   - Phone number with voice capabilities

2. Deepgram - [deepgram.com](https://deepgram.com)

   - API Key
   - Project ID

3. ElevenLabs - [elevenlabs.io](https://elevenlabs.io)

   - API Key
   - Voice ID (default provided: `21m00Tcm4TlvDq8ikWAM`)

4. OpenRouter - [openrouter.ai](https://openrouter.ai) (Provided by Partner)

   - API Key
   - Model: `google/gemini-2.5-flash` (default)

5. Stripe - [stripe.com](https://stripe.com)

   - Public Key (test mode)
   - Secret Key (test mode)
   - Webhook Signing Secret
   - Price IDs for subscriptions

6. MongoDB (Provided by Partner) - Connection string to your database instance

### Backend Setup

Configure the environment file voice-agent/backend/voice-agent.env.sh with required variables

Minimum required variables:

- `MONGODB_URI` - MongoDB connection string
- `PORT` - Server port (default: 27284)
- `TWILIO_ACCOUNT_SID` - Twilio account identifier
- `TWILIO_AUTH_TOKEN` - Twilio authentication token
- `DEEPGRAM_API_KEY` - Deepgram API key
- `DEEPGRAM_PROJECT_ID` - Deepgram project ID
- `ELEVENLABS_API_KEY` - ElevenLabs API key
- `OPEN_ROUTER_API_KEY` - OpenRouter API key
- `STRIPE_SECRET_KEY` - Stripe secret key
- `PUBLIC_BASE_URL` - Public URL for webhooks (use ngrok for local)

#### Terminal 1:

```bash
cd ce/sf1
bazel clean
source voice-agent/backend/voice-agent.env.sh
bazel build //voice-agent/backend/cmd/server:server
bazel run //voice-agent/backend/cmd/server:server
```

#### Terminal 2:

```bash
ngrok http --region=us 27284
```

Copy your ngrok HTTPS URL and configure Twilio to use:

- Configure Twilio: Console of Twilio -> Develop -> Phone-numbers -> Manage -> Active Numbers -> Configure -> Voice Configuration -> URLs
  - https://YOUR-NGROK-URL.ngrok.io/webhook/twilio/voice/inbound
  - https://YOUR-NGROK-URL.ngrok.io/webhook/twilio/voice/status

In sf1/voice-agent/backend/voice-agent.env.sh:

- Set both as ngrok HTTPS URL:
  - export TWILIO_WEBHOOK_BASE_URL=https://YOUR-NGROK-URL.ngrok.io
  - export PUBLIC_BASE_URL=https://YOUR-NGROK-URL.ngrok.io

If Twilio is a trial account (so only 1 phone number can be activated), in sf1/voice-agent/backend/handlers/provision_phone_number/handler.go:

- Set these to your activated number and SID:
  - const EXISTING_TWILIO_NUMBER = "+1xxxxxxxxxx"
  - const EXISTING_TWILIO_SID = "" // Placeholder SID

### Frontend Setup

Terminal 3:

```bash
cd ce/sf1/voice-agent/frontend
npm install
npm start
```

## Deployment and Github Workflow​

We use a feature-branch workflow linked to Jira tickets. We have a stable parent branch with name WI-3606_AI_Phone_Concierge_CSC301 for development and deployment. Each feature is developed on a sub-branch from the parent branch, which is merged into the parent branch for local testing by team member responsible for the feature.

Rules:

- Only one person should deploy from this branch (the deployment owner).
- Other teammates work in feature sub-branches only.
- No one pushes directly to WI-3606_AI_Phone_Concierge_CSC301 except when merging tested work.

Workflow

1. Work in your feature branch:

```bash
git checkout -b feature-yourname
```

2. Pull the latest stable branch before merging:

```bash
git checkout WI-3606_AI_Phone_Concierge_CSC301
git pull origin WI-3606_AI_Phone_Concierge_CSC301
```

5. Merge to your feature branch locally

```bash
git merge feature-yourname
```

- Resolve conflicts locally
- Test the app locally (both backend + frontend) before pushing

4. Push the tested stable version

```bash
git push origin WI-3606_AI_Phone_Concierge_CSC301
```

The branch WI-3606_AI_Phone_Concierge_CSC301 is merged to main via pull requests. Our partner’s CI pipeline runs automatically on every PR, using Nx to test affected packages and enforcing code style (Prettier), forbidden statement checks, and package change warnings. We should test on Dev for our side branches. PRs are then reviewed by the team, our mentor and the tech lead of our partner.

### Deployment:

Partner Deployment: The partner’s GitHub repository includes a separate auto-deployment pipeline to Kubernetes, which deploy automatically with PRs.

For course demo purpose, we deployed a version locally:

1. Git/GitHub Workflow:
   - Local feature branch development
   - No direct push to main (organizational constraint)
   - Frontend & backend both deploy directly from local branch
2. Deployment Tools:
   - Git/GitHub: Version control
   - Railway CLI: Backend deployment (Go + Bazel + Docker)
   - Vercel CLI: Frontend deployment (React + CDN)
   - Bazel: Backend build system
   - Docker: Backend containerization
   - React Scripts: Frontend build

#### Deploy Backend (Railway)

Terminal 1:

```bash
npm i -g @railway/cli
railway login
railway init
railway up
```

Notice:

1. Include neccessary files in ce root

- railway.toml"
- Dockerfile
- .railwayignore

2. Configure all neccessary ENV variables in Railway and then redeploy: Railway project board -> click project -> Variables -> raw editor
3. Configure Twilio to use Railway URL:

- Railway URL: Railway project board -> click project -> Settings -> Networking -> Public Networking
- Configure Twilio: Console of Twilio -> Develop -> Phone-numbers -> Manage -> Active Numbers -> Configure -> Voice Configuration -> URLs

#### Deploy Frontend (Vercel)

Terminal 2:

```bash
npm i -g vercel
cd sf1/voice-agent/frontend
vercel login
vercel --prod
```

## Coding Standards and Guidelines

We will follow consistent coding standards from our partner to ensure readability, maintainability, and collaboration. Code will be formatted using Prettier, reviewed through GitHub PRs, and follow best practices for clarity and documentation.

## Licenses

N/A, our code is developed within the partner’s private repository and governed by their internal terms. The integrated codebase is confidential and not publicly distributed, so an open-source license is unnecessary. We retain rights to reuse our own original components outside the partner’s system as long as no proprietary information is included.

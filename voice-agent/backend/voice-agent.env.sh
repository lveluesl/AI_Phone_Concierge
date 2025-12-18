#!/bin/bash

# MongoDB Configuration
export MONGODB_URI=

# Server Configuration
export PORT="27284"
export ENVIRONMENT="local"
export NODE_ENV="development"

# OpenRouter API Configuration (for AI chat responses)
export OPEN_ROUTER_API_KEY=

# OpenAI API Configuration
export OPENAI_API_KEY=

# Deepgram Configuration
export DEEPGRAM_API_KEY=""
export DEEPGRAM_PROJECT_ID="f7733787-d4cd-479a-aaab-7800fa745d82"
export DEEPGRAM_API_ENDPOINT="https://api.deepgram.com/v1"
export DEEPGRAM_WEBSOCKET_ENDPOINT="wss://api.deepgram.com/v1/listen"

# Stripe Configuration
export STRIPE_PUBLIC_KEY=
export STRIPE_SECRET_KEY=
export STRIPE_BUSINESS_PRICE_ID=  

# PRO Subscription Price IDs (updated with actual Price IDs)
export STRIPE_PRO_MONTHLY_PRICE_ID=
export STRIPE_PRO_ANNUAL_PRICE_ID=
export STRIPE_WEBHOOK_SECRET=
export STRIPE_BUSINESS_SUCCESS_URL=
export STRIPE_BUSINESS_CANCEL_URL=

export STRIPE_VOICE_AGENT_PRICE_ID=price_1SIffAFULJTIqqLKB2K4wWjR
# Voice Agent Subscription Price IDs (updated with actual Price IDs)
export STRIPE_VOICE_AGENT_MONTHLY_PRICE_ID=price_1SXP4WCJFErdtAvlW8GFsrxD  # $0.25/month Price ID
export STRIPE_VOICE_AGENT_ANNUAL_PRICE_ID=price_1SXP5pCJFErdtAvlwKf7tr82   # $2.50/year Price ID
export STRIPE_VOICE_AGENT_SUCCESS_URL=http://localhost:3000/voice-agent/success
export STRIPE_VOICE_AGENT_CANCEL_URL=http://localhost:3000/voice-agent/cancel

# Twilio Configuration
export TWILIO_ACCOUNT_SID=
export TWILIO_AUTH_TOKEN=
# For local, use ngrok link
export TWILIO_WEBHOOK_BASE_URL=https://unrepealed-unsidereal-stella.ngrok-free.dev
# Same as TWILIO_WEBHOOK_BASE_URL
export PUBLIC_BASE_URL=https://unrepealed-unsidereal-stella.ngrok-free.dev

export LLM_MODEL=google/gemini-2.5-flash

# ElevenLabs Configuration
export ELEVENLABS_API_KEY=
export ELEVENLABS_DEFAULT_VOICE_ID=21m00Tcm4TlvDq8ikWAM

# Test config (mute some of the logs)
export RPC_LOG_ENABLED="false"
export AUTH_LOG_ENABLED="false"

echo "Environment variables set for sf1/api development"
echo "DEEPGRAM_API_KEY: $DEEPGRAM_API_KEY"
echo "MONGODB_URI: $MONGODB_URI"
echo "PORT: $PORT"


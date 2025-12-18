#!/bin/bash

# MongoDB Configuration
export MONGODB_URI="mongodb://siteRootAdmin:BN4LTanm0N0t84KJdFuc@135.181.39.156:27017/centro-dev?replicaSet=rs0&authSource=admin"

# Server Configuration
export PORT="27284"
export ENVIRONMENT="local"
export NODE_ENV="development"

# OpenRouter API Configuration (for AI chat responses)
export OPEN_ROUTER_API_KEY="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"

# OpenAI API Configuration
export OPENAI_API_KEY=

# Deepgram Configuration
export DEEPGRAM_API_KEY=""
export DEEPGRAM_PROJECT_ID="f7733787-d4cd-479a-aaab-7800fa745d82"
export DEEPGRAM_API_ENDPOINT="https://api.deepgram.com/v1"
export DEEPGRAM_WEBSOCKET_ENDPOINT="wss://api.deepgram.com/v1/listen"

# Stripe Configuration
export STRIPE_PUBLIC_KEY=pk_test_51SXOtUCJFErdtAvluqg6cgE3jvcuyxsiHYkNmUqO2mHtWGFYLeV3tFUDESmDjoN34MbrZt06iEAyVzg1V0eqQ0MK00bTe5dtqE
export STRIPE_SECRET_KEY=
export STRIPE_BUSINESS_PRICE_ID=price_1SXP0OCJFErdtAvl4LntPgMB  # Updated to use new PRO Monthly price
# PRO Subscription Price IDs (updated with actual Price IDs)
export STRIPE_PRO_MONTHLY_PRICE_ID=price_1SXP0OCJFErdtAvl4LntPgMB  # CA$9.99/month Price ID
export STRIPE_PRO_ANNUAL_PRICE_ID=price_1SXP0wCJFErdtAvl51AHl0yf   # CA$99.99/year Price ID
export STRIPE_WEBHOOK_SECRET=whsec_kJw7OVAXPGESmBcNGDLsvLeYoSy4iuJL
export STRIPE_BUSINESS_SUCCESS_URL=http://localhost:3000/business/success
export STRIPE_BUSINESS_CANCEL_URL=http://localhost:3000/business/cancel

export STRIPE_VOICE_AGENT_PRICE_ID=price_1SIffAFULJTIqqLKB2K4wWjR
# Voice Agent Subscription Price IDs (updated with actual Price IDs)
export STRIPE_VOICE_AGENT_MONTHLY_PRICE_ID=price_1SXP4WCJFErdtAvlW8GFsrxD  # $0.25/month Price ID
export STRIPE_VOICE_AGENT_ANNUAL_PRICE_ID=price_1SXP5pCJFErdtAvlwKf7tr82   # $2.50/year Price ID
export STRIPE_VOICE_AGENT_SUCCESS_URL=http://localhost:3000/voice-agent/success
export STRIPE_VOICE_AGENT_CANCEL_URL=http://localhost:3000/voice-agent/cancel

# Twilio Configuration
export TWILIO_ACCOUNT_SID=
export TWILIO_AUTH_TOKEN=
# For dev environment (after dev deployment)
# export TWILIO_WEBHOOK_BASE_URL=https://api-v2-dev.savifinance-engineer.ing
# For local, use ngrok link
export TWILIO_WEBHOOK_BASE_URL=https://unrepealed-unsidereal-stella.ngrok-free.dev
# Same as TWILIO_WEBHOOK_BASE_URL
export PUBLIC_BASE_URL=https://unrepealed-unsidereal-stella.ngrok-free.dev

export LLM_MODEL=google/gemini-2.5-flash

# ElevenLabs Configuration
export ELEVENLABS_API_KEY=
export ELEVENLABS_DEFAULT_VOICE_ID=21m00Tcm4TlvDq8ikWAM

# Other Configuration
export AWS_ACCESS_KEY_ID=
export AWS_SECRET_ACCESS_KEY=
export AWS_REGION=us-east-2
export AWS_QUEUE_URL=https://sqs.us-east-2.amazonaws.com/041652386263/RecurringTransactionsDev
export AWS_EMAIL_QUEUE_URL=https://sqs.us-east-2.amazonaws.com/041652386263/EmailImportDev
export CSV_UPLOAD_QUEUE_URL=https://sqs.us-east-2.amazonaws.com/041652386263/CsvUploadDev
export CSV_UPLOAD_S3_BUCKET=savi-csv-upload-dev
export PDF_UPLOAD_QUEUE_URL=https://sqs.us-east-2.amazonaws.com/041652386263/PdfUploadDev
export PDF_UPLOAD_S3_BUCKET=savi-pdf-upload-dev
export MX_API_KEY=05957bcacac8d65239dc3e7490cd3790a4ad98be
export MX_BASIC_AUTH_VALUE=ZGU1ZGMxZDItZTUzZS00N2ZkLWJkMzktNTAxOGU0NjRiMmU3OjA1OTU3YmNhY2FjOGQ2NTIzOWRjM2U3NDkwY2QzNzkwYTRhZDk4YmU=
export REVENUECAT_WEB_API_KEY=rcb_sb_xTkpMZmkXvHaJKONbCgnrgVyW
export AWS_QUEUE_URL_CSV_EXPORT=https://sqs.us-east-2.amazonaws.com/041652386263/CsvExportDev
export ALPHA_VANTAGE_API_KEY=6U9U1979Z6LYV5OE
export COINGECKO_API_KEYS=CG-ijkDwkX2GtjjMiG91fvQnSPs,CG-57CodfhXwPgCpcu8skLkE2Ee
export USER_CONTENT_UPLOAD_S3_BUCKET=centro-user-content-dev
export BATCH_JOB_QUEUE_URL=https://sqs.us-east-2.amazonaws.com/041652386263/BatchJobDev

# Test config (mute some of the logs)
export RPC_LOG_ENABLED="false"
export AUTH_LOG_ENABLED="false"

echo "Environment variables set for sf1/api development"
echo "DEEPGRAM_API_KEY: $DEEPGRAM_API_KEY"
echo "MONGODB_URI: $MONGODB_URI"
echo "PORT: $PORT"


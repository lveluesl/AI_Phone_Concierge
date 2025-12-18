#!/bin/bash

# Set environment to local, this enables debug endpoints and disables some prod features
export ENVIRONMENT=local

export PORT=27182
export MONGODB_URI="mongodb://siteRootAdmin:BN4LTanm0N0t84KJdFuc@135.181.39.156:27017/centro-dev?replicaSet=rs0&authSource=admin"

# Plaid configuration
export PLAID_CLIENT_ID="your_plaid_client_id"
export PLAID_SECRET="your_plaid_secret"
export PLAID_ENV="sandbox"

# AWS configuration
export AWS_ACCESS_KEY_ID=
export AWS_SECRET_ACCESS_KEY=
export AWS_REGION=us-east-2

# Mail configuration (SES SMTP or fake)
# MAIL_DRIVER can be 'fake' or 'ses'
export MAIL_DRIVER=fake
export AWS_SES_FROM="no-reply@mail.financesavi.com"
# For MAIL_DRIVER=ses, set SMTP credentials below
# export AWS_SES_SMTP_USERNAME="your_ses_smtp_username"
# export AWS_SES_SMTP_PASSWORD="your_ses_smtp_password"
# Optional: override SES SMTP host (defaults to email-smtp.$AWS_REGION.amazonaws.com)
# export AWS_SES_SMTP_HOST="email-smtp.us-east-2.amazonaws.com"
# Optional: base URL for login links in local dev
export DEV_BASE_URL="http://localhost:3000"

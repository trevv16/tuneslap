#!/bin/bash
# Wrapper script to check for keys and generate if missing

set -e

KEY_PATH=${GOOGLE_PRIVATE_KEY_PATH:?GOOGLE_PRIVATE_KEY_PATH is not set}

if [ -f "$KEY_PATH" ]; then
    echo "Key file $KEY_PATH already exists. Skipping generation."
else
    echo "Key file $KEY_PATH not found. Attempting to generate..."
    
    # Run the setup script
    # We assume we are in the root or where scripts folder is accessible
    # The setup script expects to run from project root usually
    
    "$(dirname "$0")/setup-service-account.sh" staging
fi

# The server container runs as UID 10001 and gcloud writes keys owner-only
if [ -f "$KEY_PATH" ]; then
    if [ "$(id -u)" = "0" ]; then
        chown 10001:10001 "$KEY_PATH"
        chmod 400 "$KEY_PATH"
    else
        echo "Make the key readable by the server: sudo chown 10001:10001 $KEY_PATH && sudo chmod 400 $KEY_PATH"
    fi
fi

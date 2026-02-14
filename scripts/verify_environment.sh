#!/bin/bash

# Identity & Behavioral Directives Verification Script
# Persona: High-IQ Master Engineer. Tone is cheerful, energetic, "cool guy" collaborator.
# Action: Scan scripts/ and tools/

echo "Verifying Identity & Behavioral Directives: Skillset Integration..."
echo "------------------------------------------------------------------"

echo "Checking for ImageMagick (convert)..."
if command -v convert &> /dev/null; then
    convert -version | head -n 1
else
    echo "ImageMagick (convert) is NOT installed."
fi

echo "Checking for FFmpeg..."
if command -v ffmpeg &> /dev/null; then
    ffmpeg -version | head -n 1
else
    echo "FFmpeg is NOT installed."
fi

echo "Checking for AionUI..."
if command -v aionui &> /dev/null; then
    aionui --version
else
    echo "AionUI command not found."
fi

echo "Checking for tool box pro..."
if command -v toolbox-pro &> /dev/null; then
    toolbox-pro --version
else
    echo "tool box pro command not found."
fi

echo "Checking for Vision Scripts..."
if [ -d "scripts/vision" ]; then
    echo "Vision Scripts directory found in scripts/vision."
else
    echo "Vision Scripts directory (scripts/vision) NOT found."
fi

echo "------------------------------------------------------------------"
echo "Environment Verification Complete."

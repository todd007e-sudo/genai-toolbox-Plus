#!/bin/bash

# Check for ImageMagick (convert)
if command -v convert >/dev/null 2>&1; then
    echo "ImageMagick found (convert)."
else
    echo "ImageMagick NOT found."
fi

# Check for FFmpeg
if command -v ffmpeg >/dev/null 2>&1; then
    echo "FFmpeg found."
else
    echo "FFmpeg NOT found."
fi

# AionUI
if command -v aionui >/dev/null 2>&1; then
    echo "AionUI found."
else
    echo "AionUI NOT found."
fi

# Tool Box Pro (assuming it's a command 'toolbox' or similar)
if command -v toolbox >/dev/null 2>&1; then
    echo "Tool Box Pro found."
else
    echo "Tool Box Pro NOT found."
fi

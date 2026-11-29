#!/bin/bash

RELEASE_DIR="release"
mkdir bin/"$RELEASE_DIR"

CERTIFICATE="/home/b/.wails/signing/wails-codesign-selfsigned.pfx"
NAME="Fodor Bence"
TIMESTAMP_SERVER="http://timestamp.digicert.com"
SOURCE_DIR="bin"
APP="seego-launcher.exe"
INSTALLER="seego-launcher-amd64-installer.exe"
OUT_DIR="$SOURCE_DIR/$RELEASE_DIR"

osslsigncode sign -pkcs12 "$CERTIFICATE" -pass "$CERTPASS" -n "$NAME" -t "$TIMESTAMP_SERVER" -in "$SOURCE_DIR"/"$APP" -out "$OUT_DIR/$APP"
osslsigncode sign -pkcs12 "$CERTIFICATE" -pass "$CERTPASS" -n "$NAME" -t "$TIMESTAMP_SERVER" -in "$SOURCE_DIR"/"$INSTALLER" -out "$OUT_DIR/$INSTALLER"

echo "Output directory: $OUT_DIR"

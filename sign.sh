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
SEEGO_LAUNCHER_CER_NAME="SeeGO_Launcher.cer"
SEEGO_LAUNCHER_CER="$OUT_DIR/$SEEGO_LAUNCHER_CER_NAME"

osslsigncode sign -pkcs12 "$CERTIFICATE" -pass "$CERTPASS" -n "$NAME" -t "$TIMESTAMP_SERVER" -in "$SOURCE_DIR"/"$APP" -out "$OUT_DIR/$APP"
osslsigncode sign -pkcs12 "$CERTIFICATE" -pass "$CERTPASS" -n "$NAME" -t "$TIMESTAMP_SERVER" -in "$SOURCE_DIR"/"$INSTALLER" -out "$OUT_DIR/$INSTALLER"

openssl pkcs12 -in "$CERTIFICATE" -clcerts -nokeys -out "$SEEGO_LAUNCHER_CER"

sha256sum bin/release/* > bin/release/SHA256SUMS.txt

echo "Output directory: $OUT_DIR"

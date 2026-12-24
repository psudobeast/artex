#!/usr/bin/env bash
# Builds the QUANTIXA Android app: the web console with sample data (the offline demo),
# then the APK. Needs Node, JDK 17+, Gradle 8.11+ and an Android SDK (ANDROID_HOME).
# With keystore.properties next to this file the release APK is signed with that key.
set -euo pipefail
cd "$(dirname "$0")"
here=$PWD
web=$here/../../web
assets=$here/app/src/main/assets/demo
( cd "$web" && { [ -d node_modules ] || npm ci; } && NEXT_PUBLIC_MOCK=1 npm run build:static )
rm -rf "$assets"
mkdir -p "$(dirname "$assets")"
cp -r "$web/out" "$assets"
gradle --no-daemon testReleaseUnitTest lintRelease assembleRelease
ls -l app/build/outputs/apk/release/*.apk

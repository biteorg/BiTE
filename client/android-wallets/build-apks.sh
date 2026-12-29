#!/usr/bin/env bash
# Builds and signs the 9 Maths Wallet Android apps (run from client/).
#
# Each app is the BiTE Capacitor shell with its own app ID
# (com.bitcoinhighschool.mathswallets.<id>) and name, loading one wallet of
# the live site (server.url). Players sign in inside the app; accounts and
# balances stay on BitcoinHighSchool.com. Every APK is checked to be signed
# with the Maths Wallets key (MW_CERT_SHA256) before it is kept.
#
# Needs: MW_KEYSTORE_B64, MW_KEYSTORE_PASSWORD, MW_CERT_SHA256, MW_VERSION_CODE.
set -euo pipefail

SITE="${MW_SITE_URL:-https://bitcoinhighschool.com}"
OUT="${MW_OUT:-$PWD/android-wallets/out}"
: "${MW_KEYSTORE_B64:?missing}" "${MW_KEYSTORE_PASSWORD:?missing}" "${MW_CERT_SHA256:?missing}" "${MW_VERSION_CODE:?missing}"
[[ "$MW_VERSION_CODE" =~ ^[0-9]+$ ]] || { echo "MW_VERSION_CODE must be a number"; exit 1; }
VERSION_NAME="1.0.$MW_VERSION_CODE"
WANT_CERT=$(printf '%s' "$MW_CERT_SHA256" | tr -d ':' | tr 'A-F' 'a-f')
[ "${#WANT_CERT}" = 64 ] || { echo "MW_CERT_SHA256 is not a SHA-256 fingerprint"; exit 1; }

BT="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}/build-tools"
BT_DIR=$( (ls -d "$BT"/*/ 2>/dev/null || true) | sort -V | tail -1)
APKSIGNER="${APKSIGNER:-${BT_DIR}apksigner}"
AAPT2="${AAPT2:-${BT_DIR}aapt2}"
GRADLE="${GRADLE:-./gradlew}"
[ -x "$APKSIGNER" ] || command -v "$APKSIGNER" >/dev/null || { echo "apksigner not found at $APKSIGNER"; exit 1; }
[ -x "$AAPT2" ] || command -v "$AAPT2" >/dev/null || { echo "aapt2 not found at $AAPT2"; exit 1; }
echo "Using $APKSIGNER and $AAPT2"

# The SHA-256 fingerprint of the certificate an APK is signed with, lower-case hex.
cert_of() {
  local out
  out=$("$APKSIGNER" verify --verbose --print-certs "$1" 2>&1) || { echo "apksigner says $1 does not verify:" >&2; echo "$out" | tail -40 >&2; return 1; }
  printf '%s\n' "$out" | grep -ioE 'certificate SHA-256 digest: [0-9a-f:]+' | head -1 | sed 's/.*: //' | tr -d ':' | tr 'A-F' 'a-f' || true
  if ! printf '%s\n' "$out" | grep -qiE 'certificate SHA-256 digest: '; then
    echo "apksigner gave no certificate for $1. Its output:" >&2; echo "$out" | tail -40 >&2
  fi
}

# The apps load the live site, so the bundled web folder is only a placeholder.
mkdir -p dist
[ -f dist/index.html ] || echo '<!doctype html><title>Maths Wallets</title><p>Loading BitcoinHighSchool.com…</p>' > dist/index.html
npx cap sync android

GRADLE_FILE=android/app/build.gradle
STRINGS=android/app/src/main/res/values/strings.xml
CONFIG=android/app/src/main/assets/capacitor.config.json
# Originals are kept outside android/: Android rejects stray files in res/.
ORIG=$(mktemp -d)
cp "$GRADLE_FILE" "$ORIG/build.gradle"
cp "$STRINGS" "$ORIG/strings.xml"
grep -q 'applicationId "com.bitcoinhighschool.app"' "$ORIG/build.gradle" || { echo "build.gradle changed shape: applicationId not found"; exit 1; }
grep -q 'versionCode 1$' "$ORIG/build.gradle" || { echo "build.gradle changed shape: versionCode not found"; exit 1; }

# Signing: android/app/build.gradle reads android/keystore.properties (gitignored).
umask 077
printf '%s' "$MW_KEYSTORE_B64" | base64 -d > android/mw-signing.p12
cat > android/keystore.properties <<PROPS
storeFile=mw-signing.p12
storePassword=$MW_KEYSTORE_PASSWORD
keyAlias=mathswallets
keyPassword=$MW_KEYSTORE_PASSWORD
PROPS
trap 'rm -f android/mw-signing.p12 android/keystore.properties' EXIT

mkdir -p "$OUT"
node -e 'for (const a of require("./android-wallets/apps.json")) console.log([a.id, a.name, a.path].join("\t"))' |
while IFS=$'\t' read -r ID NAME APPPATH; do
  [[ "$ID" =~ ^[a-z0-9]+$ ]] || { echo "bad app id: $ID"; exit 1; }
  APP_ID="com.bitcoinhighschool.mathswallets.$ID"
  echo "== $NAME ($APP_ID) -> $SITE$APPPATH"

  sed -e "s/applicationId \"com.bitcoinhighschool.app\"/applicationId \"$APP_ID\"/" \
      -e "s/versionCode 1\$/versionCode $MW_VERSION_CODE/" \
      -e "s/versionName \"1.0\"/versionName \"$VERSION_NAME\"/" "$ORIG/build.gradle" > "$GRADLE_FILE"
  sed -e "s#<string name=\"app_name\">.*</string>#<string name=\"app_name\">$NAME</string>#" \
      -e "s#<string name=\"title_activity_main\">.*</string>#<string name=\"title_activity_main\">$NAME</string>#" \
      -e "s#<string name=\"package_name\">.*</string>#<string name=\"package_name\">$APP_ID</string>#" \
      -e "s#<string name=\"custom_url_scheme\">.*</string>#<string name=\"custom_url_scheme\">$APP_ID</string>#" "$ORIG/strings.xml" > "$STRINGS"
  APP_ID="$APP_ID" NAME="$NAME" URL="$SITE$APPPATH" node -e '
    const c = { appId: process.env.APP_ID, appName: process.env.NAME, webDir: "dist",
                server: { url: process.env.URL, androidScheme: "https" } };
    require("fs").writeFileSync(process.argv[1], JSON.stringify(c, null, 2));' "$CONFIG"

  (cd android && $GRADLE assembleRelease -q)
  APK="$OUT/maths-wallet-$ID.apk"
  cp android/app/build/outputs/apk/release/app-release.apk "$APK"

  GOT_CERT=$(cert_of "$APK")
  if [ "$GOT_CERT" != "$WANT_CERT" ]; then
    echo "$APK is not signed with the Maths Wallets key (got '$GOT_CERT')"
    ls -l android/app/build/outputs/apk/release/ || true
    exit 1
  fi
  BADGE=$("$AAPT2" dump badging "$APK" | head -1)
  [[ "$BADGE" == *"name='$APP_ID'"* && "$BADGE" == *"versionCode='$MW_VERSION_CODE'"* ]] || { echo "wrong package: $BADGE"; exit 1; }
  unzip -p "$APK" assets/capacitor.config.json | grep -q "\"url\": \"$SITE$APPPATH\"" || { echo "$APK does not open $SITE$APPPATH"; exit 1; }
  echo "   OK: signed with the Maths Wallets key, $APP_ID v$VERSION_NAME, opens $APPPATH"
done

cp "$ORIG/build.gradle" "$GRADLE_FILE"
cp "$ORIG/strings.xml" "$STRINGS"
rm -rf "$ORIG"
(cd "$OUT" && sha256sum maths-wallet-*.apk > SHA256SUMS && ls -l)

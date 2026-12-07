#!/usr/bin/env bash
# 从 CraneKit 模板生成一个新工程：改名、改 Bundle ID，并保持三端一致。
# 用法：scripts/bootstrap.sh <AppName> <bundle.id> [--yes]
# 示例：scripts/bootstrap.sh Acme com.acme.app --yes

set -euo pipefail

usage() {
  echo "用法: $0 <AppName> <bundle.id> [--yes]" >&2
  echo "示例: $0 Acme com.acme.app --yes" >&2
  exit 64
}

APP_NAME=""
BUNDLE_ID=""
ASSUME_YES="false"

for arg in "$@"; do
  case "$arg" in
    --yes|-y) ASSUME_YES="true" ;;
    -h|--help) usage ;;
    *)
      if [[ -z "$APP_NAME" ]]; then
        APP_NAME="$arg"
      elif [[ -z "$BUNDLE_ID" ]]; then
        BUNDLE_ID="$arg"
      else
        echo "多余的参数: $arg" >&2
        usage
      fi
      ;;
  esac
done

[[ -n "$APP_NAME" && -n "$BUNDLE_ID" ]] || usage
[[ "$APP_NAME" =~ ^[A-Za-z][A-Za-z0-9]*$ ]] || { echo "AppName 必须是字母开头的纯字母数字，例如 Acme" >&2; exit 65; }
[[ "$BUNDLE_ID" =~ ^[A-Za-z][A-Za-z0-9]*(\.[A-Za-z0-9_-]+)+$ ]] || { echo "Bundle ID 形如 com.acme.app" >&2; exit 65; }

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

IOS_DIR="apps/${APP_NAME}IOS"
ANDROID_DIR="apps/${APP_NAME}Android"
HARMONY_DIR="apps/${APP_NAME}HarmonyOS"

if [[ -e "$IOS_DIR" || -e "$ANDROID_DIR" || -e "$HARMONY_DIR" ]]; then
  echo "目标目录已存在，请换一个 AppName 或先清理：" >&2
  echo "  $IOS_DIR" >&2
  echo "  $ANDROID_DIR" >&2
  echo "  $HARMONY_DIR" >&2
  exit 66
fi

echo "工程根目录: $ROOT"
echo "App 名称:   $APP_NAME"
echo "Bundle ID:  $BUNDLE_ID"
echo "将重命名:"
echo "  apps/CraneIOS       -> $IOS_DIR"
echo "  apps/CraneAndroid   -> $ANDROID_DIR"
echo "  apps/CraneHarmonyOS -> $HARMONY_DIR"

if [[ "$ASSUME_YES" != "true" ]]; then
  read -r -p "继续？[y/N] " answer
  [[ "$answer" == "y" || "$answer" == "Y" ]] || exit 1
fi

python3 - "$ROOT" "$APP_NAME" "$BUNDLE_ID" <<'PY'
import os
import sys

root, app, bundle = sys.argv[1], sys.argv[2], sys.argv[3]
lower = app.lower()

renames = [
    ("apps/CraneIOS", f"apps/{app}IOS"),
    ("apps/CraneAndroid", f"apps/{app}Android"),
    ("apps/CraneHarmonyOS", f"apps/{app}HarmonyOS"),
]
for src, dst in renames:
    src_path = os.path.join(root, src)
    if os.path.isdir(src_path):
        os.rename(src_path, os.path.join(root, dst))

# Android 包目录跟随 Bundle ID，保持源码路径与 package 一致。
old_pkg = "com/novlearn/crane"
new_pkg = bundle.replace(".", "/")
android_root = os.path.join(root, f"apps/{app}Android/app/src")
for base, dirs, _files in os.walk(android_root):
    if os.path.basename(base) == "java":
        candidate = os.path.join(base, old_pkg)
        if os.path.isdir(candidate):
            target = os.path.join(base, new_pkg)
            os.makedirs(os.path.dirname(target), exist_ok=True)
            if os.path.exists(target):
                raise SystemExit(f"目标包目录已存在: {target}")
            os.rename(candidate, target)

# iOS 文件名/目录名。
ios_root = os.path.join(root, f"apps/{app}IOS")
ios_moves = [
    (f"{app}IOS.xcodeproj", f"{app}IOS.xcodeproj"),
]
for name in ["CraneIOS.xcodeproj", "CraneIOS", "CraneIOSTests", "CraneIOSUITests"]:
    src = os.path.join(ios_root, name)
    if name == "CraneIOS.xcodeproj":
        dst = os.path.join(ios_root, f"{app}IOS.xcodeproj")
    elif name == "CraneIOS":
        dst = os.path.join(ios_root, f"{app}IOS")
    elif name == "CraneIOSTests":
        dst = os.path.join(ios_root, f"{app}IOSTests")
    else:
        dst = os.path.join(ios_root, f"{app}IOSUITests")
    if os.path.exists(src):
        os.rename(src, dst)

scheme_dir = os.path.join(ios_root, f"{app}IOS.xcodeproj/xcshareddata/xcschemes")
if os.path.isdir(scheme_dir):
    for name in os.listdir(scheme_dir):
        if name.startswith("CraneIOS") and name.endswith(".xcscheme"):
            os.rename(
                os.path.join(scheme_dir, name),
                os.path.join(scheme_dir, name.replace("CraneIOS", f"{app}IOS", 1)),
            )

replacements = [
    ("com.novlearn.crane.CraneIOSUITests", f"{bundle}.uitests"),
    ("com.novlearn.crane.CraneIOSTests", f"{bundle}.tests"),
    ("com.novlearn.crane.CraneIOS", bundle),
    ("com.novlearn.crane", bundle),
    ("CraneIOSUITests", f"{app}IOSUITests"),
    ("CraneIOSTests", f"{app}IOSTests"),
    ("CraneIOS", f"{app}IOS"),
    ("CraneAndroid", f"{app}Android"),
    ("CraneHarmonyOS", f"{app}HarmonyOS"),
    ("CraneKit", app),
    ("crane_preferences", f"{lower}_preferences"),
    ("crane-harmony", f"{lower}-harmony"),
]

text_exts = {
    ".swift", ".plist", ".pbxproj", ".xcscheme", ".xcconfig",
    ".kt", ".kts", ".gradle", ".xml", ".json5", ".json", ".toml",
    ".ets", ".ts", ".md", ".sh", ".properties", ".xcstrings", ".txt",
}
skip_parts = {".git", ".archive", ".gradle", "build", "node_modules", "oh_modules", "Pods"}

for base, dirs, files in os.walk(root):
    dirs[:] = [d for d in dirs if d not in skip_parts]
    for filename in files:
        path = os.path.join(base, filename)
        if path == os.path.join(root, "scripts/bootstrap.sh"):
            continue
        if os.path.splitext(filename)[1] not in text_exts:
            continue
        try:
            with open(path, "r", encoding="utf-8") as handle:
                content = handle.read()
        except (UnicodeDecodeError, OSError):
            continue
        updated = content
        for old, new in replacements:
            updated = updated.replace(old, new)
        if updated != content:
            with open(path, "w", encoding="utf-8") as handle:
                handle.write(updated)

print("重命名与文本替换完成。")
PY

echo
echo "完成。下一步："
echo "  cd apps/${APP_NAME}IOS && xcodebuild -project ${APP_NAME}IOS.xcodeproj -scheme ${APP_NAME}IOS build"
echo "  cd apps/${APP_NAME}Android && ./gradlew :app:assembleDebug"
echo "  cd apps/${APP_NAME}HarmonyOS && hvigorw assembleHap --mode module -p product=default"
echo "再按 README 修改 API 地址、图标与签名配置。"

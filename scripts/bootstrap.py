#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
从本模板生成新工程：目录改名、品牌串替换、Go 模块改写、三端图标生成。

改名范围覆盖：
  apps/CraneIOS -> apps/<App>IOS            （Xcode target / scheme / Bundle ID）
  apps/CraneAndroid -> apps/<App>Android    （Gradle namespace / applicationId / 包目录）
  apps/CraneHarmonyOS -> apps/<App>HarmonyOS（bundleName / 模块引用）
  apps/crane-web -> apps/<slug>-web         （Next.js 官网）
  apps/crane-admin -> apps/<slug>-admin     （Umi 后台，含 src/services/crane -> src/services/<slug>）
  services/gin-template                     （Go module path 一并改写）

不处理：deploy/（本地生产配置，不随仓库分发）、.git、.archive 与各类构建产物。
"""

from __future__ import annotations

import argparse
import os
import re
import sys
from pathlib import Path

# 目录级跳过：构建产物、依赖、版本库和本地生产配置
SKIP_DIRS = {
    ".git", ".archive", ".gradle", ".hvigor", ".idea", ".next", ".umi", ".umi-production",
    "__pycache__", ".venv", "bin", "build", "coverage", "deploy", "dist",
    "node_modules", "oh_modules", "Pods", "uploads",
}

TEXT_EXTS = {
    ".swift", ".plist", ".pbxproj", ".xcscheme", ".xcconfig",
    ".kt", ".kts", ".gradle", ".xml", ".json5", ".json", ".toml",
    ".ets", ".ts", ".tsx", ".js", ".mjs", ".css", ".less", ".html",
    ".go", ".mod",
    ".md", ".sh", ".py", ".properties", ".xcstrings", ".txt", ".svg",
    ".yml", ".yaml", ".conf", ".env", ".example", ".sql", ".http",
    ".proto", ".webmanifest", ".gitignore",
}

# 原项目专属文档，模板不该带走
PROJECT_DOCS = ["feature-parity.md", "membership.md", "reference-casdoor.md"]

PRIMARY = "#B03A2E"

SELF_FILES = {"scripts/bootstrap.py", "scripts/bootstrap.sh"}


def log(msg: str) -> None:
    print(msg)


def write_file(root: str, path: str, data, encoding: str | None = None) -> bool:
    """往项目里的文件写内容；路径解析后跑到了 root 外面就不写，返回 False。

    脚本只该改模板自己的文件。路径里夹了 ..、或者是指向别处的软链时，
    解析出来的真实路径会落在 root 之外，这时写一行提示并跳过，不中断整个流程。
    不传 [encoding] 按二进制写。
    """
    real_root = os.path.realpath(root)
    real = os.path.realpath(path)
    if real != real_root and not real.startswith(real_root + os.sep):
        log(f"  ! 路径在项目目录之外，不写：{path}")
        return False
    if encoding is None:
        Path(path).write_bytes(data)
    else:
        Path(path).write_text(data, encoding=encoding)
    return True


def reverse_domain(bundle_id: str) -> str:
    return ".".join(reversed(bundle_id.split(".")))


def build_replacements(app: str, slug: str, bundle: str, module_root: str,
                       domain: str, repo: str, company: str) -> list[tuple[str, str]]:
    """顺序敏感：长串先替换，避免前缀被短串截断。"""
    return [
        # Bundle ID 及其测试 target
        ("com.aurvis.crane.CraneIOSUITests", f"{bundle}.uitests"),
        ("com.aurvis.crane.CraneIOSTests", f"{bundle}.tests"),
        ("com.aurvis.crane.CraneIOS", bundle),
        ("com.aurvis.crane", bundle),
        # Go module、线上地址与联系方式
        ("aurvis.cn/crane-starter", module_root),
        ("https://github.com/ameng1024/CraneStarter", repo),
        ("support@aurvis.com.cn", f"support@{domain}"),
        ("crane.aurvis.com.cn", domain),
        ("aurvis.com.cn", domain),
        ("杭州极光新视科技有限责任公司", company),
        ("杭州极光新视科技", company),
        ("aurvis", slug),
        # 三端 target / scheme / 模块名
        ("CraneIOSUITests", f"{app}IOSUITests"),
        ("CraneIOSTests", f"{app}IOSTests"),
        ("CraneIOS", f"{app}IOS"),
        ("CraneAndroid", f"{app}Android"),
        ("CraneHarmonyOS", f"{app}HarmonyOS"),
        ("CraneStarter", app),
        # 品牌后缀资源与存储键
        ("crane_session", f"{slug}_session"),
        ("crane_preferences", f"{slug}_preferences"),
        ("crane_token", f"{slug}_token"),
        ("crane_demo", f"{slug}_demo"),
        ("crane-harmony", f"{slug}-harmony"),
        ("crane-logo", f"{slug}-logo"),
        ("crane-icon", f"{slug}-icon"),
        ("crane-kit", f"{slug}-kit"),
        # 小写品牌串：域名、docker 服务名、深链 scheme、库表前缀
        ("cranestarter.dev", domain),
        ("cranestarter-api", f"{slug}-api"),
        ("cranestarter_feedback", f"{slug}_feedback"),
        ("cranestarter", slug),
        ("crane_", f"{slug}_"),
        # 前端工程与服务层目录
        ("services/crane", f"services/{slug}"),
        ("crane-web", f"{slug}-web"),
        ("crane-admin", f"{slug}-admin"),
        # 设计系统与类名前缀（最后兜底，只影响 CamelCase 标识符）
        ("Crane", app),
    ]


def iter_text_files(root: str):
    for base, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        for name in files:
            path = os.path.join(base, name)
            ext = os.path.splitext(name)[1].lower()
            if ext not in TEXT_EXTS and name != ".gitignore":
                continue
            rel = os.path.relpath(path, root)
            if rel in SELF_FILES:
                continue
            yield path, rel


def plan_dir_renames(root: str, app: str, slug: str, bundle: str) -> list[tuple[str, str]]:
    pairs = [
        ("apps/CraneIOS", f"apps/{app}IOS"),
        ("apps/CraneAndroid", f"apps/{app}Android"),
        ("apps/CraneHarmonyOS", f"apps/{app}HarmonyOS"),
        ("apps/crane-web", f"apps/{slug}-web"),
        ("apps/crane-admin", f"apps/{slug}-admin"),
    ]
    renames = [(a, b) for a, b in pairs if os.path.isdir(os.path.join(root, a))]

    # admin 的服务层目录要等父目录改名后再动，所以按新路径登记
    if os.path.isdir(os.path.join(root, "apps/crane-admin/src/services/crane")):
        renames.append((
            f"apps/{slug}-admin/src/services/crane",
            f"apps/{slug}-admin/src/services/{slug}",
        ))

    # Android 源码包目录跟随 Bundle ID（判存在用旧路径，实际改的是改名后的新路径）
    old_pkg = "com/aurvis/crane"
    new_pkg = bundle.replace(".", "/")
    if old_pkg != new_pkg:
        for variant in ("main", "test", "androidTest"):
            old_path = os.path.join(root, "apps/CraneAndroid/app/src", variant, "java", old_pkg)
            if os.path.isdir(old_path):
                renames.append((
                    f"apps/{app}Android/app/src/{variant}/java/{old_pkg}",
                    f"apps/{app}Android/app/src/{variant}/java/{new_pkg}",
                ))
    return renames


def plan_public_asset_renames(root: str, slug: str, dir_renames: list[tuple[str, str]]) -> list[tuple[str, str]]:
    """public 下的 crane-* 静态资源跟随品牌改名；目录已改名的按下新路径计算。"""
    dir_map = dict(dir_renames)
    renames: list[tuple[str, str]] = []
    apps_dir = os.path.join(root, "apps")
    if not os.path.isdir(apps_dir):
        return renames
    for app_dir in sorted(os.listdir(apps_dir)):
        public = os.path.join(apps_dir, app_dir, "public")
        if not os.path.isdir(public):
            continue
        for name in sorted(os.listdir(public)):
            if not name.startswith("crane-"):
                continue
            src = os.path.join(public, name)
            dst = os.path.join(public, slug + name[len("crane"):])
            src_rel = os.path.relpath(src, root)
            dst_rel = os.path.relpath(dst, root)
            for old_dir, new_dir in dir_map.items():
                if src_rel.startswith(old_dir + os.sep):
                    src_rel = new_dir + src_rel[len(old_dir):]
                    dst_rel = new_dir + dst_rel[len(old_dir):]
                    break
            renames.append((src_rel, dst_rel))
    return renames


# ---------------------------------------------------------------- 图标生成

def _font(size: int):
    from PIL import ImageFont

    candidates = [
        "/System/Library/Fonts/Supplemental/Arial Bold.ttf",
        "/System/Library/Fonts/Helvetica.ttc",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
    ]
    for path in candidates:
        if os.path.exists(path):
            try:
                return ImageFont.truetype(path, size)
            except OSError:
                continue
    try:
        return ImageFont.load_default(size=size)
    except TypeError:
        return ImageFont.load_default()


def _initial_icon(letter: str, size: int, rounded: bool = True):
    from PIL import Image, ImageDraw

    img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    if rounded:
        draw.rounded_rectangle(
            [0, 0, size - 1, size - 1],
            radius=int(size * 0.22),
            fill=PRIMARY,
        )
    else:
        # iOS / 鸿蒙由系统自己裁圆角，源图必须满幅
        draw.rectangle([0, 0, size - 1, size - 1], fill=PRIMARY)
    font = _font(int(size * 0.48))
    try:
        draw.text((size / 2, size / 2), letter, font=font, fill="#FFFFFF", anchor="mm")
    except (ValueError, TypeError):
        draw.text((size * 0.3, size * 0.28), letter, font=font, fill="#FFFFFF")
    return img


def _source_icon(path: str, size: int):
    from PIL import Image

    img = Image.open(path).convert("RGBA")
    width, height = img.size
    side = min(width, height)
    left = (width - side) // 2
    top = (height - side) // 2
    img = img.crop((left, top, left + side, top + side))
    return img.resize((size, size), Image.LANCZOS)


def _flatten(img, bg: str):
    from PIL import Image

    canvas = Image.new("RGB", img.size, bg)
    canvas.paste(img, mask=img.split()[-1])
    return canvas


def _circular(img):
    from PIL import Image, ImageDraw

    mask = Image.new("L", img.size, 0)
    ImageDraw.Draw(mask).ellipse([0, 0, img.size[0] - 1, img.size[1] - 1], fill=255)
    out = Image.new("RGBA", img.size, (0, 0, 0, 0))
    out.paste(img, (0, 0), mask)
    return out


def _foreground(img, canvas_size: int, ratio: float, letter: str | None):
    """Android 自适应图标前景：透明画布 + 居中主体（安全区约 66%）。"""
    from PIL import Image, ImageDraw

    canvas = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
    inner = int(canvas_size * ratio)
    if letter:
        # 前景层只放白色字母，底色交给 background 层
        art = Image.new("RGBA", (inner, inner), (0, 0, 0, 0))
        draw = ImageDraw.Draw(art)
        font = _font(int(inner * 0.48))
        try:
            draw.text((inner / 2, inner / 2), letter, font=font, fill="#FFFFFF", anchor="mm")
        except (ValueError, TypeError):
            draw.text((inner * 0.3, inner * 0.28), letter, font=font, fill="#FFFFFF")
    else:
        art = img.resize((inner, inner), Image.LANCZOS)
    offset = (canvas_size - inner) // 2
    canvas.paste(art, (offset, offset), art)
    return canvas


def generate_icons(root: str, app: str, slug: str, icon_path: str | None, dry_run: bool) -> list[str]:
    """按三端目录约定铺图标。返回人类可读的动作列表。"""
    actions: list[str] = []
    ios_root = os.path.join(root, "apps", f"{app}IOS", f"{app}IOS")
    android_res = os.path.join(root, "apps", f"{app}Android", "app", "src", "main", "res")
    harmony_entry = os.path.join(root, "apps", f"{app}HarmonyOS", "entry", "src", "main", "resources", "base", "media")
    harmony_scope = os.path.join(root, "apps", f"{app}HarmonyOS", "AppScope", "resources", "base", "media")

    letter = app[0].upper() if app else "A"
    label = f"自定义图 {os.path.basename(icon_path)}" if icon_path else f"占位图（首字母 {letter}）"

    try:
        from PIL import Image  # noqa: F401
    except ImportError:
        return ["跳过图标：未安装 Pillow（pip3 install pillow），三端仍是模板原图标"]

    def base(size: int, rounded: bool = True):
        if icon_path:
            return _source_icon(icon_path, size)
        return _initial_icon(letter, size, rounded=rounded)

    if dry_run:
        return [
            f"iOS AppIcon-1024.png ← {label}",
            f"Android mipmap-*/ic_launcher(.round).png ← {label}，并改自适应图标",
            f"鸿蒙 app_icon.png / brand_mark.png ← {label}",
            "assets/logo/logo.png ← 同图",
        ]

    # iOS：App Store 不接受带 alpha 的图标
    ios_icon = os.path.join(ios_root, "Assets.xcassets", "AppIcon.appiconset", "AppIcon-1024.png")
    if os.path.isdir(os.path.dirname(ios_icon)):
        _flatten(base(1024, rounded=False), "#FFFFFF").save(ios_icon, "PNG")
        actions.append(f"iOS  {os.path.relpath(ios_icon, root)}")

    # Android：legacy mipmap + 自适应图标（minSdk 31，实际走 adaptive）
    if os.path.isdir(android_res):
        densities = {"mdpi": 48, "hdpi": 72, "xhdpi": 96, "xxhdpi": 144, "xxxhdpi": 192}
        for bucket, size in densities.items():
            folder = os.path.join(android_res, f"mipmap-{bucket}")
            if not os.path.isdir(folder):
                continue
            square = base(size)
            square.save(os.path.join(folder, "ic_launcher.png"), "PNG")
            _circular(square).save(os.path.join(folder, "ic_launcher_round.png"), "PNG")
            for legacy in ("ic_launcher.webp", "ic_launcher_round.webp"):
                legacy_path = os.path.join(folder, legacy)
                if os.path.exists(legacy_path):
                    os.remove(legacy_path)
        actions.append("Android mipmap-*/ic_launcher.png + ic_launcher_round.png（移除 webp）")

        foreground = _foreground(
            base(432, rounded=False) if icon_path else None,
            432,
            0.60,
            None if icon_path else letter,
        )
        nodpi = os.path.join(android_res, "drawable-nodpi")
        os.makedirs(nodpi, exist_ok=True)
        foreground.save(os.path.join(nodpi, "ic_launcher_foreground.png"), "PNG")

        legacy_fg = os.path.join(android_res, "drawable", "ic_launcher_foreground.xml")
        if os.path.exists(legacy_fg):
            os.remove(legacy_fg)
        bg_color = "#FFFFFF" if icon_path else PRIMARY
        write_file(
            root,
            os.path.join(android_res, "drawable", "ic_launcher_background.xml"),
            '<?xml version="1.0" encoding="utf-8"?>\n'
            '<shape xmlns:android="http://schemas.android.com/apk/res/android" android:shape="rectangle">\n'
            f'    <solid android:color="{bg_color}" />\n'
            "</shape>\n",
            "utf-8",
        )
        adaptive = (
            '<?xml version="1.0" encoding="utf-8"?>\n'
            '<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">\n'
            '    <background android:drawable="@drawable/ic_launcher_background" />\n'
            '    <foreground android:drawable="@drawable/ic_launcher_foreground" />\n'
            "</adaptive-icon>\n"
        )
        for name in ("ic_launcher.xml", "ic_launcher_round.xml"):
            path = os.path.join(android_res, "mipmap-anydpi", name)
            if os.path.isdir(os.path.dirname(path)):
                write_file(root, path, adaptive, "utf-8")
        actions.append("Android 自适应图标改为 raster 前景（去掉 monochrome 引用）")

    # 鸿蒙：AppScope 与 entry 各一份 app_icon，头像用 brand_mark
    harmony_icon = _flatten(base(512, rounded=False), "#FFFFFF")
    for folder in (harmony_entry, harmony_scope):
        if os.path.isdir(folder):
            harmony_icon.save(os.path.join(folder, "app_icon.png"), "PNG")
    mark = os.path.join(harmony_entry, "brand_mark.png")
    if os.path.isdir(harmony_entry):
        harmony_icon.save(mark, "PNG")
        actions.append("鸿蒙 app_icon.png（AppScope + entry）/ brand_mark.png")

    # Android 头像品牌图
    android_mark = os.path.join(android_res, "drawable", "brand_mark.png")
    if os.path.isdir(os.path.dirname(android_mark)):
        _flatten(base(512), "#FFFFFF").save(android_mark, "PNG")
        actions.append("Android drawable/brand_mark.png")

    # 品牌源文件
    logo = os.path.join(root, "assets", "logo", "logo.png")
    if os.path.isdir(os.path.dirname(logo)):
        _flatten(base(1024), "#FFFFFF").save(logo, "PNG")
        actions.append("assets/logo/logo.png")

    return actions


# ---------------------------------------------------------------- 主流程

def apply_renames(root: str, renames: list[tuple[str, str]], dry: bool) -> list[str]:
    done = []
    for src, dst in renames:
        src_abs = os.path.join(root, src)
        dst_abs = os.path.join(root, dst)
        if not os.path.exists(src_abs):
            continue
        if os.path.exists(dst_abs):
            log(f"  ! 跳过改名（目标已存在）：{src} -> {dst}")
            continue
        if not dry:
            os.makedirs(os.path.dirname(dst_abs), exist_ok=True)
            os.rename(src_abs, dst_abs)
        done.append(f"{src} -> {dst}")
    return done


def apply_replacements(root: str, replacements: list[tuple[str, str]], dry: bool):
    """返回 (改动文件数, 替换次数, {相对路径: 次数})。"""
    changed = 0
    total = 0
    per_file: dict[str, int] = {}
    for path, rel in iter_text_files(root):
        try:
            with open(path, "rb") as fh:
                raw = fh.read()
            text = raw.decode("utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        updated = text
        hits = 0
        for old, new in replacements:
            count = updated.count(old)
            if count:
                updated = updated.replace(old, new)
                hits += count
        if hits:
            # 没写成的不计数：换了却写不进去的文件，不该出现在「已改写」里
            if not dry and not write_file(root, path, updated.encode("utf-8")):
                continue
            changed += 1
            total += hits
            per_file[rel] = hits
    return changed, total, per_file


def scan_leftovers(root: str) -> list[str]:
    patterns = ["aurvis", "极光新视", "CraneStarter", "CraneIOS", "CraneAndroid", "CraneHarmonyOS",
                "Crane", "crane-web", "crane-admin", "crane_"]
    found: dict[str, str] = {}
    for path, rel in iter_text_files(root):
        try:
            with open(path, "r", encoding="utf-8", errors="ignore") as fh:
                text = fh.read()
        except OSError:
            continue
        for pat in patterns:
            if pat in text:
                found.setdefault(rel, pat)
                break
    return [f"{rel}（{pat}）" for rel, pat in sorted(found.items())]


def list_symbol_paths(root: str, exclude: set[str] | None = None) -> list[str]:
    """源码里带 Crane 前缀的文件/目录（改完后应随之改名）。"""
    exclude = exclude or set()
    hits = []
    for base, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        for name in files + dirs:
            if "Crane" not in name:
                continue
            rel = os.path.relpath(os.path.join(base, name), root)
            if rel in exclude:
                continue
            hits.append(rel)
    return sorted(hits)


def rename_symbol_files(root: str, app: str, dry: bool) -> list[str]:
    """把 CraneCard.kt / CraneApp.swift 这类文件与目录改成新品牌前缀。"""
    done: list[str] = []
    for _ in range(4):
        moved = False
        for base, dirs, files in os.walk(root, topdown=False):
            dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
            for name in files + dirs:
                if "Crane" not in name:
                    continue
                src = os.path.join(base, name)
                dst = os.path.join(base, name.replace("Crane", app))
                if os.path.exists(dst):
                    log(f"  ! 跳过改名（目标已存在）：{os.path.relpath(src, root)}")
                    continue
                if not dry:
                    os.rename(src, dst)
                done.append(os.path.relpath(src, root))
                moved = True
        if dry or not moved:
            break
    return done


def prune_docs(root: str, dry: bool) -> list[str]:
    removed = []
    for name in PROJECT_DOCS:
        path = os.path.join(root, "docs", name)
        if os.path.exists(path):
            if not dry:
                os.remove(path)
            removed.append(f"docs/{name}")
    return removed


def write_after_bootstrap(root: str, app: str, slug: str, bundle: str, module_root: str,
                          domain: str, repo: str, company: str, dry: bool) -> str:
    lines = [
        f"# {app} 上线前待办",
        "",
        "由 `scripts/bootstrap.sh` 生成。下面每一项都还带着模板默认值，替换后才能上线。",
        "",
        "## 已自动处理",
        "",
        f"- Bundle ID / applicationId / bundleName：`{bundle}`",
        f"- Go module：`{module_root}/gin-template`",
        f"- 官网与后台目录：`apps/{slug}-web`、`apps/{slug}-admin`",
        f"- 线上域名占位：`{domain}`",
        f"- 代码托管占位：`{repo}`",
        "",
        "## 需要手动确认",
        "",
        "1. **API 地址**：三端 `AppConfig` 里的 base URL 仍是模板值，改成自己的域名。",
        "2. **图标**：当前是首字母占位图；换成品牌图后按 iOS / Android / 鸿蒙三端目录手工替换，或用 `--icon` 在副本上重新生成再拷回。",
        "3. **签名**：iOS 在 Xcode 里选自己的 Team；鸿蒙在 DevEco 自动生成签名，`build-profile.json5` 的 `signingConfigs` 不要提交。",
        "4. **部署**：`deploy/` 是本地生产配置，未随模板分发；需要时从模板仓库复制 `deploy/production/.env.example` 重新生成。",
        f"5. **法务文本**：`apps/{slug}-web/app/legal/content/` 里的运营主体已替换为「{company}」，条款内容仍需按自己业务逐条核对。",
        "6. **文档**：`docs/architecture.md`、`design-system.md`、`new-feature.md` 可直接沿用；原项目的业务文档已移除。",
        "",
    ]
    content = "\n".join(lines)
    if not dry:
        path = os.path.join(root, "docs", "after-bootstrap.md")
        os.makedirs(os.path.dirname(path), exist_ok=True)
        write_file(root, path, content, "utf-8")
    return "docs/after-bootstrap.md"


def main() -> int:
    parser = argparse.ArgumentParser(
        prog="bootstrap.sh",
        description="从本模板生成新工程",
        add_help=False,
    )
    parser.add_argument("app", help="应用名，大驼峰，如 Acme")
    parser.add_argument("bundle", help="Bundle ID，如 com.acme.app")
    parser.add_argument("--slug", help="前端与资源前缀，默认应用名小写")
    parser.add_argument("--module", help="Go module 根路径，默认 Bundle ID 倒序 + slug")
    parser.add_argument("--domain", default="example.com", help="线上域名，默认 example.com")
    parser.add_argument("--repo", help="代码托管地址，默认 github.com/your-org/<slug>")
    parser.add_argument("--company", default="你的公司主体", help="法务文本里的运营主体名称")
    parser.add_argument("--icon", help="1024x1024 PNG，用作三端图标；不给则生成首字母占位图")
    parser.add_argument("--keep-docs", action="store_true", help="保留 docs/ 下原项目业务文档")
    parser.add_argument("--no-icons", action="store_true", help="不生成图标")
    parser.add_argument("--dry-run", action="store_true", help="只打印计划，不改文件")
    parser.add_argument("--yes", "-y", action="store_true", help="跳过确认")
    parser.add_argument("--help", "-h", action="help", help="显示帮助")
    args = parser.parse_args()

    app = args.app
    bundle = args.bundle
    slug = args.slug or app.lower()

    if not (app and app[0].isupper() and app.isalnum()):
        log("AppName 必须是大驼峰（字母开头、首字母大写、纯字母数字），例如 Acme")
        return 65
    if not re.fullmatch(r"[A-Za-z][A-Za-z0-9]*(\.[A-Za-z0-9_-]+)+", bundle):
        log("Bundle ID 形如 com.acme.app")
        return 65
    if not re.fullmatch(r"[a-z][a-z0-9]*(-[a-z0-9]+)*", slug):
        log("slug 只能用小写字母、数字和连字符，例如 acme 或 acme-app")
        return 65
    if args.icon and not os.path.isfile(args.icon):
        log(f"图标文件不存在：{args.icon}")
        return 66

    module_root = args.module or f"{reverse_domain(bundle)}/{slug}"
    repo = args.repo or f"https://github.com/your-org/{slug}"

    root = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
    os.chdir(root)

    dir_renames = plan_dir_renames(root, app, slug, bundle)
    file_renames = plan_public_asset_renames(root, slug, dir_renames)
    replacements = build_replacements(app, slug, bundle, module_root, args.domain, repo, args.company)

    conflicts = []
    for src, dst in dir_renames + file_renames:
        if os.path.exists(os.path.join(root, src)) and os.path.exists(os.path.join(root, dst)):
            conflicts.append(dst)
    if conflicts:
        log("目标路径已存在，先清理再重跑：")
        for item in conflicts:
            log(f"  {item}")
        return 67

    log("=" * 62)
    log(f"应用名   : {app}")
    log(f"Bundle ID: {bundle}")
    log(f"slug     : {slug}")
    log(f"Go module: {module_root}/gin-template")
    log(f"域名     : {args.domain}")
    log(f"仓库     : {repo}")
    log(f"运营主体 : {args.company}")
    log("=" * 62)
    log("目录改名：")
    for src, dst in dir_renames:
        log(f"  {src} -> {dst}")
    if file_renames:
        log("静态资源改名：")
        for src, dst in file_renames:
            log(f"  {src} -> {dst}")

    if args.dry_run:
        # 试算替换量，不落盘
        changed, total, per_file = apply_replacements(root, replacements, dry=True)
        log("")
        log(f"预计改写 {changed} 个文本文件，共 {total} 处品牌串。")
        for rel, hits in sorted(per_file.items(), key=lambda kv: -kv[1])[:8]:
            log(f"  {hits:>4} 处  {rel}")
        log("")
        log("图标计划：")
        for line in generate_icons(root, app, slug, args.icon, dry_run=True) if not args.no_icons else ["已用 --no-icons 跳过"]:
            log(f"  {line}")
        log("")
        symbol_paths = list_symbol_paths(root, {src for src, _ in dir_renames} | {src for src, _ in file_renames})
        log(f"符号文件改名：{len(symbol_paths)} 个（Crane 前缀 -> {app}）")
        for item in symbol_paths[:6]:
            log(f"  {item}")
        if len(symbol_paths) > 6:
            log(f"  ……其余 {len(symbol_paths) - 6} 个")
        log("")
        log("文档计划：")
        for name in PROJECT_DOCS:
            if os.path.exists(os.path.join(root, "docs", name)):
                log(f"  移除 docs/{name}")
        log(f"  新增 docs/after-bootstrap.md")
        log("")
        log("dry-run 结束，未改动任何文件。去掉 --dry-run 执行。")
        return 0

    if not args.yes:
        answer = input("继续？[y/N] ").strip().lower()
        if answer not in ("y", "yes"):
            log("已取消。")
            return 1

    done_dirs = apply_renames(root, dir_renames, dry=False)
    done_files = apply_renames(root, file_renames, dry=False)

    # 改名后重新计算路径，替换按新目录走
    changed, total, per_file = apply_replacements(root, replacements, dry=False)
    symbol_renamed = rename_symbol_files(root, app, dry=False)

    icon_actions = [] if args.no_icons else generate_icons(root, app, slug, args.icon, dry_run=False)
    docs_removed = [] if args.keep_docs else prune_docs(root, dry=False)
    after_doc = write_after_bootstrap(root, app, slug, bundle, module_root, args.domain, repo, args.company, dry=False)

    log("")
    log(f"完成：目录改名 {len(done_dirs)} 项，静态资源 {len(done_files)} 项，"
        f"符号文件 {len(symbol_renamed)} 个，改写 {changed} 个文件 / {total} 处品牌串。")
    if icon_actions:
        log("图标：")
        for line in icon_actions:
            log(f"  {line}")
    if docs_removed:
        log("移除原项目文档：" + "、".join(docs_removed))
    log(f"生成：{after_doc}")

    leftovers = scan_leftovers(root)
    log("")
    if leftovers:
        log(f"仍有模板残留 {len(leftovers)} 处，需要人工确认：")
        for item in leftovers[:20]:
            log(f"  - {item}")
        if len(leftovers) > 20:
            log(f"  ……其余 {len(leftovers) - 20} 处")
    else:
        log("残留扫描：未发现 aurvis / CraneStarter / CraneIOS 等模板串。")

    log("")
    log("下一步：")
    log(f"  cd apps/{app}IOS && xcodebuild -project {app}IOS.xcodeproj -scheme {app}IOS build")
    log(f"  cd apps/{app}Android && ./gradlew :app:assembleDebug")
    log(f"  cd apps/{app}HarmonyOS && hvigorw assembleHap --mode module -p product=default")
    log(f"  cd services/gin-template && go build ./...")
    log("再按 docs/after-bootstrap.md 替换 API 地址、域名与签名配置。")
    return 0


if __name__ == "__main__":
    sys.exit(main())

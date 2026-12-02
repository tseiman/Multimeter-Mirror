#!/usr/bin/env python3
"""Check or update all version fields without modifying signing settings."""
import argparse
import pathlib
import plistlib
import re
import sys

root = pathlib.Path(__file__).resolve().parents[1]
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("version", nargs="?")
parser.add_argument("--build", type=int)
parser.add_argument("--check", action="store_true")
args = parser.parse_args()
if args.version and (args.check or not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", args.version) or args.build is None or args.build < 1):
    parser.error("Updating requires version X.Y.Z and --build N (N > 0)")
if not args.version and args.build is not None:
    parser.error("--build requires a version")

mobile = root / "cmd/multimetermirror/mobile.go"
fyne = root / "FyneApp.toml"
plists = [root / "Info.plist", root / "iOS/Info.plist"]
if args.version:
    (root / "VERSION").write_text(args.version + "\n")
    mobile.write_text(re.sub(r'const appVersion = "[^"]+"', 'const appVersion = "' + args.version + '"', mobile.read_text()))
    text = re.sub(r'Version = "[^"]+"', 'Version = "' + args.version + '"', fyne.read_text())
    fyne.write_text(re.sub(r'Build = [0-9]+', 'Build = ' + str(args.build), text))
    for path in plists:
        data = plistlib.loads(path.read_bytes())
        data["CFBundleShortVersionString"] = args.version
        data["CFBundleVersion"] = str(args.build)
        path.write_bytes(plistlib.dumps(data))
    text = mobile.read_text()
    mobile.write_text(re.sub(r'(Version: appVersion, Build: )[0-9]+', lambda m: m[1] + str(args.build), text))

version = (root / "VERSION").read_text().strip()
text = fyne.read_text()
values = {"app": re.search(r'const appVersion = "([^"]+)"', mobile.read_text())[1], "fyne": re.search(r'Version = "([^"]+)"', text)[1]}
build = re.search(r'Build = ([0-9]+)', text)[1]
errors = []
for path in plists:
    data = plistlib.loads(path.read_bytes())
    values[str(path.relative_to(root))] = data["CFBundleShortVersionString"]
    if str(data["CFBundleVersion"]) != build:
        errors.append(str(path.relative_to(root)) + ": build differs")
metadata_build = re.search(r'Version: appVersion, Build: ([0-9]+)', mobile.read_text())[1]
if metadata_build != build:
    errors.append("App metadata build differs")
for name, value in values.items():
    if value != version:
        errors.append(name + ": " + value + " != " + version)
if errors:
    sys.exit("\n".join(errors))
print("Version " + version + " / build " + build + ": consistent")

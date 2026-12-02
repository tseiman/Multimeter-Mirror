#!/usr/bin/env python3
"""Build Go/Fyne for iOS without querying a signing identity or keychain.

Xcode runs this phase, then signs the app using the team selected by its user.
Standalone usage builds an unsigned binary; it does not install or launch apps.
"""
import argparse
import os
import pathlib
import platform
import shutil
import subprocess

root = pathlib.Path(__file__).resolve().parent
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--simulator', action='store_true')
parser.add_argument('--output')
parser.add_argument('--xcode', action='store_true')
args = parser.parse_args()
env = dict(os.environ)
go = shutil.which('go') or '/usr/local/go/bin/go'
if args.xcode:
    simulator = env.get('PLATFORM_NAME') == 'iphonesimulator'
    sdk = env.get('SDKROOT') or subprocess.check_output(['xcrun', '--sdk', 'iphonesimulator' if simulator else 'iphoneos', '--show-sdk-path'], text=True).strip()
    output = pathlib.Path(env['TARGET_BUILD_DIR']) / env['EXECUTABLE_PATH']
    architectures = env.get('ARCHS', '').split()
else:
    simulator = args.simulator
    sdk = subprocess.check_output(['xcrun', '--sdk', 'iphonesimulator' if simulator else 'iphoneos', '--show-sdk-path'], text=True).strip()
    architectures = [platform.machine() if simulator else 'arm64']
    output = pathlib.Path(args.output or root / 'dist' / ('MultimeterMirror-simulator' if simulator else 'MultimeterMirror-ios'))
if not architectures:
    architectures = [platform.machine() if simulator else 'arm64']
clang = subprocess.check_output(['xcrun', '--find', 'clang'], text=True).strip()
output.parent.mkdir(parents=True, exist_ok=True)
minimum = env.get('IPHONEOS_DEPLOYMENT_TARGET', '15.0')
flag = '-mios-simulator-version-min=' if simulator else '-miphoneos-version-min='
binaries = []
for architecture in architectures:
    goarch = {'arm64': 'arm64', 'x86_64': 'amd64'}.get(architecture)
    if not goarch:
        raise SystemExit('Unsupported iOS architecture: ' + architecture)
    flags = '-isysroot ' + sdk + ' ' + flag + minimum + ' -arch ' + architecture + ' -DGLES_SILENCE_DEPRECATION'
    env.update(GOOS='ios', GOARCH=goarch, CGO_ENABLED='1', CC=clang, CGO_CFLAGS=flags, CGO_LDFLAGS=flags)
    destination = output if len(architectures) == 1 else output.with_name(output.name + '-' + architecture)
    subprocess.run([go, 'build', '-trimpath', '-ldflags=-s -w', '-o', str(destination), './cmd/multimetermirror'], cwd=root, env=env, check=True)
    binaries.append(destination)
if len(binaries) > 1:
    subprocess.run(['xcrun', 'lipo', '-create', *map(str, binaries), '-output', str(output)], check=True)
    for binary in binaries:
        binary.unlink()
if args.xcode:
    resources = pathlib.Path(env['TARGET_BUILD_DIR']) / env['UNLOCALIZED_RESOURCES_FOLDER_PATH']
    for language_dir in (root / 'resources' / 'localizations').glob('*.lproj'):
        destination = resources / language_dir.name
        destination.mkdir(parents=True, exist_ok=True)
        shutil.copy2(language_dir / 'InfoPlist.strings', destination / 'InfoPlist.strings')
print('iOS binary:', output)

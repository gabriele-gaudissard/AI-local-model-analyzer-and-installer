'use strict';

// Fail before native acceptance if the image or process is a different target.
const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const targets = {
  'ubuntu-latest': ['linux', 'x64', 'amd64'],
  'ubuntu-24.04-arm': ['linux', 'arm64', 'arm64'],
  'windows-latest': ['win32', 'x64', 'amd64'],
  'macos-15': ['darwin', 'arm64', 'arm64'],
  'macos-26': ['darwin', 'arm64', 'arm64'],
  'macos-26-intel': ['darwin', 'x64', 'amd64'],
  'macos-15-intel': ['darwin', 'x64', 'amd64'],
};
const label = process.argv[2];
const target = targets[label];
assert.ok(target, `Unrecognized native runner label: ${label}`);
assert.equal(process.platform, target[0], 'Native operating system differs from target');
assert.equal(process.arch, target[1], 'Node process architecture differs from target');
const evidence = { label, platform: process.platform, processArch: process.arch,
  source: process.env.GITHUB_SHA || null, runner: process.env.RUNNER_NAME || null,
  imageOS: process.env.ImageOS || null, imageVersion: process.env.ImageVersion || null };
if (process.platform !== 'win32') {
  evidence.uname = execFileSync('uname', ['-m'], { encoding: 'utf8' }).trim();
  assert.equal(evidence.uname, target[1] === 'arm64' ? (process.platform === 'linux' ? 'aarch64' : 'arm64') : 'x86_64');
}
if (process.platform === 'darwin' && process.arch === 'arm64') {
  evidence.arm64Hardware = execFileSync('sysctl', ['-n', 'hw.optional.arm64'], { encoding: 'utf8' }).trim();
  assert.equal(evidence.arm64Hardware, '1', 'Apple Silicon hardware is required');
}
if (process.argv.includes('--go')) {
  evidence.go = JSON.parse(execFileSync('go', ['env', '-json', 'GOHOSTOS', 'GOHOSTARCH', 'GOOS', 'GOARCH'], { encoding: 'utf8' }));
  const expectedOS = process.platform === 'win32' ? 'windows' : process.platform;
  for (const key of ['GOHOSTOS', 'GOOS']) assert.equal(evidence.go[key], expectedOS);
  for (const key of ['GOHOSTARCH', 'GOARCH']) assert.equal(evidence.go[key], target[2], 'Native Go tests must not be cross-compiled');
}
console.log('Verified native runner:', JSON.stringify(evidence));

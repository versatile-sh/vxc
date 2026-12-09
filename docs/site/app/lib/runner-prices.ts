/** One GitHub-hosted runner, its short and full name and its price per minute, as GitHub's runner pricing page lists it. */
export type Runner = { id: string; short: string; name: string; usd: number };

/** The page the runner prices were copied from, and the day they were read. */
export const RUNNER_SOURCE = { url: 'https://docs.github.com/en/billing/reference/actions-runner-pricing', accessed: '2026-12-09' };

/** The GitHub-hosted runners a team is likely on; the default is the 4-core Linux runner the benchmarks ran on. */
export const RUNNERS: readonly Runner[] = [
  { id: 'linux_slim', short: 'Linux 1-core', name: 'Linux 1-core (x64)', usd: 0.002 },
  { id: 'linux', short: 'Linux 2-core', name: 'Linux 2-core (x64)', usd: 0.006 },
  { id: 'linux_arm', short: 'Linux 2-core arm', name: 'Linux 2-core (arm64)', usd: 0.005 },
  { id: 'linux_4_core', short: 'Linux 4-core', name: 'Linux 4-core (x64)', usd: 0.012 },
  { id: 'linux_8_core', short: 'Linux 8-core', name: 'Linux 8-core (x64)', usd: 0.022 },
  { id: 'linux_16_core', short: 'Linux 16-core', name: 'Linux 16-core (x64)', usd: 0.042 },
  { id: 'linux_32_core', short: 'Linux 32-core', name: 'Linux 32-core (x64)', usd: 0.082 },
  { id: 'linux_64_core', short: 'Linux 64-core', name: 'Linux 64-core (x64)', usd: 0.162 },
  { id: 'linux_4_core_arm', short: 'Linux 4-core arm', name: 'Linux 4-core (arm64)', usd: 0.008 },
  { id: 'linux_8_core_arm', short: 'Linux 8-core arm', name: 'Linux 8-core (arm64)', usd: 0.014 },
  { id: 'linux_16_core_arm', short: 'Linux 16-core arm', name: 'Linux 16-core (arm64)', usd: 0.026 },
  { id: 'windows', short: 'Windows 2-core', name: 'Windows 2-core (x64)', usd: 0.01 },
  { id: 'windows_4_core', short: 'Windows 4-core', name: 'Windows 4-core (x64)', usd: 0.022 },
  { id: 'windows_8_core', short: 'Windows 8-core', name: 'Windows 8-core (x64)', usd: 0.042 },
  { id: 'macos', short: 'macOS 4-core', name: 'macOS 3 or 4-core', usd: 0.062 },
  { id: 'macos_l', short: 'macOS 12-core', name: 'macOS 12-core', usd: 0.077 },
  { id: 'macos_xl', short: 'macOS 5-core M2', name: 'macOS 5-core (M2 Pro)', usd: 0.102 },
];

/** The runner the calculator starts on. */
export const DEFAULT_RUNNER = 'linux_4_core';

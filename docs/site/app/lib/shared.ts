export const appName = 'vxc';
export const docsRoute = '/docs';
export const siteUrl = 'https://vxc.versatile.sh';
export const repoUrl = 'https://github.com/versatile-sh/vxc';
export const repoName = 'versatile-sh/vxc';
export const org = {
  name: 'Versatile',
  url: 'https://versatile.sh',
  github: 'https://github.com/versatile-sh',
  discord: 'https://discord.gg/h92jrzRK2H',
  x: 'https://x.com/versatile_sh',
  bluesky: 'https://bsky.app/profile/versatile.sh',
  email: 'hello@versatile.sh',
};

/** The oldest Go that installs vxc, which fetches the toolchain it is built with when yours is older; the code a tool checks may target any Go version. */
export const goMin = '1.21';

/** The install command of the vxc entry binary, served through the vanity import path of this site. */
export const installCommand = 'go install vxc.versatile.sh/cmd/vxc@latest';

/** Puts the minimum Go version into a sentence of the copy. */
export const withGo = (text: string) => text.replaceAll('{go}', goMin);

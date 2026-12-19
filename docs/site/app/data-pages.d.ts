declare module 'virtual:vxc-data-pages' {
  const paths: string[];
  export default paths;
  export const files: ReturnType<typeof import('../src/data-pages').sourceFiles>;
}

interface Window {
  __reactRouterDataRouter?: { state: { navigation: import('react-router').Navigation } };
  __reactRouterManifest?: { version: string };
}

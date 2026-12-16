declare module 'virtual:vxc-data-pages' {
  const paths: string[];
  export default paths;
}

interface Window {
  __reactRouterDataRouter?: { state: { navigation: import('react-router').Navigation } };
  __reactRouterManifest?: { version: string };
}

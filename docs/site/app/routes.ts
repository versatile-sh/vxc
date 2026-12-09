import { route, type RouteConfig } from '@react-router/dev/routes';

export default [
  route(':lang?', 'routes/home.tsx'),
  route(':lang?/docs/*', 'routes/docs.tsx'),
  route(':lang?/resources', 'routes/resources.tsx'),
  route(':lang?/sponsor', 'routes/sponsor.tsx'),
  route(':lang?/playground', 'routes/playground.tsx'),
  route('api/search', 'routes/search.ts'),
  route('*', 'routes/not-found.tsx'),
] satisfies RouteConfig;

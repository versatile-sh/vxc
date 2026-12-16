import { createElement, type ReactElement } from 'react';
import {
  ArrowDownUp,
  ArrowRightLeft,
  BookOpen,
  Bot,
  Braces,
  Cpu,
  EyeOff,
  FileText,
  FlaskConical,
  Activity,
  Gauge,
  GitPullRequest,
  Hammer,
  Info,
  Layers,
  Library,
  ListChecks,
  Lock,
  Package,
  Rocket,
  ScanSearch,
  Settings2,
  ShieldCheck,
  Sparkles,
  Terminal,
  TextAlignStart,
  TriangleAlert,
  Users,
  Wrench,
  Workflow,
  Zap,
  type LucideIcon,
} from 'lucide-react';

/** The sections of the docs sidebar that carry an icon. */
export type SectionIcon = 'introduction' | 'vxlint' | 'vxfmt' | 'vxtest' | 'configure' | 'features' | 'rules' | 'migration' | 'reference' | 'linters' | 'resources' | 'contribute';

const sections: Record<SectionIcon, LucideIcon> = {
  introduction: BookOpen,
  vxlint: ScanSearch,
  vxfmt: TextAlignStart,
  vxtest: FlaskConical,
  configure: Settings2,
  features: Sparkles,
  rules: ListChecks,
  migration: ArrowRightLeft,
  reference: Library,
  linters: Layers,
  resources: Package,
  contribute: GitPullRequest,
};

const pages: Record<string, LucideIcon> = {
  guide: BookOpen,
  'getting-started': Rocket,
  quickstart: Rocket,
  configuration: Settings2,
  'coding-agents': Bot,
  editors: Braces,
  ci: Workflow,
  'nested-configs': Layers,
  'automatic-fixes': Wrench,
  'ignore-files': EyeOff,
  'ignore-comments': EyeOff,
  'false-positives': TriangleAlert,
  'multi-file-analysis': Layers,
  'output-formats': FileText,
  'type-aware': ShieldCheck,
  cache: Zap,
  'result-cache': Zap,
  'new-code': Sparkles,
  'custom-rules': Hammer,
  migrate: ArrowRightLeft,
  'vs-golangci-lint': ArrowDownUp,
  'vs-gofmt-and-goimports': ArrowDownUp,
  'migrate-from-golangci-lint': ArrowRightLeft,
  cli: Terminal,
  'config-file-reference': Settings2,
  'lsp-config-reference': Settings2,
  'exit-codes': Terminal,
  versioning: Package,
  benchmarks: Gauge,
  'benchmark-grid': Gauge,
  'benchmark-methodology': Gauge,
  performance: Zap,
  conformance: ListChecks,
  parity: ArrowDownUp,
  sorting: ArrowDownUp,
  'beyond-gofmt': Sparkles,
  formatters: TextAlignStart,
  'language-support': Braces,
  'unsupported-features': TriangleAlert,
  selection: ListChecks,
  safety: Lock,
  resources: Cpu,
  sharding: Layers,
  stats: Gauge,
  telemetry: Activity,
  adopting: Rocket,
  usecases: Users,
  'ci-month': Workflow,
  troubleshooting: Wrench,
  projects: Package,
  releases: Package,
  about: Info,
  contribute: GitPullRequest,
  development: Hammer,
  'adding-rules': ListChecks,
  testing: FlaskConical,
  profiling: Gauge,
  docs: FileText,
  security: Lock,
  architecture: Cpu,
  'type-checker': ShieldCheck,
  terminology: BookOpen,
};

const bare = ['/rules/', '/linters/'];

function element(Icon: LucideIcon): ReactElement {
  return createElement(Icon);
}

/** The icon of a sidebar section. */
export function sectionIcon(key: SectionIcon): ReactElement {
  return element(sections[key]);
}

/** The icon of a docs page by the last segment of its path, a plain page icon when none fits, and none for the generated rule and linter pages, where hundreds of equal icons would only add noise. */
export function pageIcon(path: string): ReactElement | undefined {
  if (bare.some((part) => path.includes(part))) return undefined;
  const slug = path.split('/').pop() ?? '';
  return element(pages[slug] ?? FileText);
}

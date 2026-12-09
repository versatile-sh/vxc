import type { Lang } from '@/lib/i18n';

export type PlaygroundCopy = {
  meta: { title: string; description: string };
  title: string;
  lead: string;
  tabs: { format: string; lint: string };
  examples: string;
  exampleNames: Record<string, string>;
  editor: string;
  loading: string;
  failed: string;
  retry: string;
  formatted: string;
  changed: (n: number) => string;
  diff: string;
  output: string;
  apply: string;
  copy: string;
  copied: string;
  share: string;
  shared: string;
  options: Record<'simplify' | 'fumpt' | 'imports', { name: string; hint: string }>;
  optionsLabel: string;
  findings: (n: number) => string;
  none: string;
  syntaxError: string;
  rulesTitle: string;
  rulesLead: string;
  rulesOnly: string;
  optIn: string;
  categories: Record<string, string>;
  unchanged: (n: number) => string;
  private: string;
  size: string;
};

export const copy: Record<Lang, PlaygroundCopy> = {
  en: {
    meta: {
      title: 'Playground · vxc',
      description: 'Paste Go code and run vxfmt and the syntax rules of vxlint in your browser. Nothing is uploaded: both tools run as WebAssembly on your machine.',
    },
    title: 'Try vxfmt and vxlint',
    lead: 'Paste Go code. vxfmt shows the diff it would apply and vxlint lists its findings with line and column. Both run as WebAssembly in this tab, so your code never leaves the page.',
    tabs: { format: 'vxfmt', lint: 'vxlint' },
    examples: 'Examples',
    exampleNames: { format: 'Imports and spacing', fumpt: 'Blank lines and var', lint: 'Init and comments', hot: 'Hot-path rules' },
    editor: 'Go source',
    loading: 'Loading the WebAssembly build',
    failed: 'The WebAssembly build did not load.',
    retry: 'Try again',
    formatted: 'Already formatted. vxfmt changes nothing.',
    changed: (n) => `${n} ${n === 1 ? 'line' : 'lines'} changed`,
    diff: 'Diff',
    output: 'Output',
    apply: 'Apply to editor',
    copy: 'Copy',
    copied: 'Copied',
    share: 'Copy link',
    shared: 'Link copied',
    options: {
      simplify: { name: 'gofmt -s', hint: 'Simplify composite literals, slices and ranges' },
      fumpt: { name: 'gofumpt', hint: 'The stricter style of gofumpt' },
      imports: { name: 'goimports', hint: 'Group and sort imports; it adds and removes none here' },
    },
    optionsLabel: 'Passes',
    findings: (n) => `${n} ${n === 1 ? 'finding' : 'findings'}`,
    none: 'No findings from the rules switched on.',
    syntaxError: 'Syntax error',
    rulesTitle: 'Rules',
    rulesLead: 'The playground runs the syntax rules of vxlint: they read one file and need no packages. Rules that read a module, a layout or a configuration file, and every typed rule, run only in the command.',
    rulesOnly: 'Run only in the command: layout, deny-import, import-policy, file-header, adr-ref, nolint-unused and the typed rules.',
    optIn: 'off by default',
    categories: { correctness: 'Correctness', suspicious: 'Suspicious', style: 'Style', perf: 'Performance', restriction: 'Restriction', pedantic: 'Pedantic' },
    unchanged: (n) => `${n} unchanged ${n === 1 ? 'line' : 'lines'}`,
    private: 'Runs in your browser. Nothing is sent to a server.',
    size: 'WebAssembly build, downloaded once when this page opens.',
  },
  'pt-br': {
    meta: {
      title: 'Playground · vxc',
      description: 'Cole código Go e rode o vxfmt e as regras de sintaxe do vxlint no navegador. Nada é enviado: as duas ferramentas rodam como WebAssembly na sua máquina.',
    },
    title: 'Experimente o vxfmt e o vxlint',
    lead: 'Cole código Go. O vxfmt mostra o diff que aplicaria e o vxlint lista os achados com linha e coluna. As duas rodam como WebAssembly nesta aba, então o código nunca sai da página.',
    tabs: { format: 'vxfmt', lint: 'vxlint' },
    examples: 'Exemplos',
    exampleNames: { format: 'Imports e espaçamento', fumpt: 'Linhas em branco e var', lint: 'Init e comentários', hot: 'Regras de caminho quente' },
    editor: 'Código Go',
    loading: 'Carregando a versão em WebAssembly',
    failed: 'A versão em WebAssembly não carregou.',
    retry: 'Tentar de novo',
    formatted: 'Já está formatado. O vxfmt não muda nada.',
    changed: (n) => `${n} ${n === 1 ? 'linha alterada' : 'linhas alteradas'}`,
    diff: 'Diff',
    output: 'Saída',
    apply: 'Aplicar no editor',
    copy: 'Copiar',
    copied: 'Copiado',
    share: 'Copiar link',
    shared: 'Link copiado',
    options: {
      simplify: { name: 'gofmt -s', hint: 'Simplifica literais compostos, fatias e ranges' },
      fumpt: { name: 'gofumpt', hint: 'O estilo mais estrito do gofumpt' },
      imports: { name: 'goimports', hint: 'Agrupa e ordena os imports; aqui não adiciona nem remove nenhum' },
    },
    optionsLabel: 'Passos',
    findings: (n) => `${n} ${n === 1 ? 'achado' : 'achados'}`,
    none: 'Nenhum achado das regras ligadas.',
    syntaxError: 'Erro de sintaxe',
    rulesTitle: 'Regras',
    rulesLead: 'O playground roda as regras de sintaxe do vxlint: elas leem um arquivo e não precisam de pacotes. As regras que leem um módulo, um layout ou um arquivo de configuração, e todas as regras tipadas, rodam só no comando.',
    rulesOnly: 'Rodam só no comando: layout, deny-import, import-policy, file-header, adr-ref, nolint-unused e as regras tipadas.',
    optIn: 'desligada por padrão',
    categories: { correctness: 'Correção', suspicious: 'Suspeitas', style: 'Estilo', perf: 'Desempenho', restriction: 'Restrição', pedantic: 'Pedantes' },
    unchanged: (n) => `${n} ${n === 1 ? 'linha igual' : 'linhas iguais'}`,
    private: 'Roda no seu navegador. Nada é enviado a um servidor.',
    size: 'Versão em WebAssembly, baixada uma vez ao abrir esta página.',
  },
};

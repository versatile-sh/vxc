import type { Lang } from './i18n';

const en = {
  first: 'go toolkit',
  title: ['Lint and format Go', 'without the wait'],
  lead: 'The same results as golangci-lint and gofmt, in a fraction of the time.',
  install: { label: 'How to install', go: 'Go', mise: 'mise', script: 'No Go here', agent: 'Ask my agent', copy: 'Copy the command', copied: 'Copied' },
  start: 'Get started',
  numbers: 'See the numbers',
  race: {
    title: 'The same job, at its real pace',
    memory: '{size} of memory',
    pick: 'The job',
    jobs: { vxlint: 'Lint', vxfmt: 'Format', vxtest: 'Test' } as Record<string, string>,
    when: { cold: 'with empty caches', runs: 'nothing changed', edit: 'after a small change' } as Record<string, string>,
    again: 'Run it again',
    faster: 'faster',
    on: 'on {repo}, {when}',
    median: 'Median of {n} public repositories: {median}, from {lo} to {hi}.',
    preview: 'vxtest is in preview: its flags and its output can still change.',
    taken: { runs: ['run', 'runs'], record: 'The record' },
    how: 'How we measure',
  },
  tools: {
    title: 'Seven tools become two',
    say: 'Start with the slowest step. There is nothing to migrate.',
    guide: 'Read the guide',
    preview: 'Preview',
    does: {
      vxlint: 'All 115 linters in one run, with the config you have.',
      vxfmt: 'Six formatters in one pass.',
      vxtest: 'Only the tests that a change can reach.',
    } as Record<string, string>,
  },
  same: {
    title: 'Same output, or it does not count',
    say: 'Both linters, on {total} public repositories.',
    identical: 'repositories with the same findings',
    known: 'differ only where the code does not load, or both tools fail',
    different: 'differ because of a linter',
    link: 'How they were compared',
  },
  savings: {
    title: 'What the wait costs in a month',
    say: 'Set your team. The seconds come from recorded runs.',
    coin: 'Each coin is {sum}.',
    again: 'Lint is being measured again, so it is not in the sum.',
    counted: 'What is in the sum',
  },
  questions: { title: 'Questions' },
  close: { title: ['Lint before you commit.', 'It is already done.'] },
};

const ptBr: typeof en = {
  first: 'go toolkit',
  title: ['Lint e formatação de Go', 'sem a espera'],
  lead: 'O mesmo resultado do golangci-lint e do gofmt, numa fração do tempo.',
  install: { label: 'Como instalar', go: 'Go', mise: 'mise', script: 'Sem Go aqui', agent: 'Pedir ao agente', copy: 'Copiar o comando', copied: 'Copiado' },
  start: 'Começar',
  numbers: 'Ver os números',
  race: {
    title: 'O mesmo trabalho, no ritmo real',
    memory: '{size} de memória',
    pick: 'O trabalho',
    jobs: { vxlint: 'Lint', vxfmt: 'Formatação', vxtest: 'Testes' },
    when: { cold: 'com os caches vazios', runs: 'sem mudanças', edit: 'depois de uma mudança pequena' },
    again: 'Rodar de novo',
    faster: 'mais rápido',
    on: 'no {repo}, {when}',
    median: 'Mediana de {n} repositórios públicos: {median}, de {lo} a {hi}.',
    preview: 'O vxtest está em prévia: as flags e a saída dele ainda podem mudar.',
    taken: { runs: ['execução', 'execuções'], record: 'O registro' },
    how: 'Como a gente mede',
  },
  tools: {
    title: 'Sete ferramentas viram duas',
    say: 'Comece pelo passo mais lento. Não tem nada para migrar.',
    guide: 'Ler o guia',
    preview: 'Prévia',
    does: {
      vxlint: 'Os 115 linters numa execução, com a configuração que você tem.',
      vxfmt: 'Seis formatadores em uma passada.',
      vxtest: 'Só os testes que uma mudança alcança.',
    },
  },
  same: {
    title: 'Mesma saída, ou não vale',
    say: 'Os dois linters, em {total} repositórios públicos.',
    identical: 'repositórios com os mesmos achados',
    known: 'diferem só onde o código não carrega, ou as duas ferramentas falham',
    different: 'diferem por causa de um linter',
    link: 'Como eles foram comparados',
  },
  savings: {
    title: 'Quanto a espera custa por mês',
    say: 'Coloque o seu time. Os segundos vêm de execuções registradas.',
    coin: 'Cada moeda vale {sum}.',
    again: 'O lint está sendo medido de novo, então fica fora da soma.',
    counted: 'O que entra na soma',
  },
  questions: { title: 'Perguntas' },
  close: { title: ['Lint antes do commit.', 'Já terminou.'] },
};

/** The words of the home page, in each language. */
export const homeCopy: Record<Lang, typeof en> = { en, 'pt-br': ptBr };

export type HomeCopy = typeof en;

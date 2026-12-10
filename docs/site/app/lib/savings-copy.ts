import type { Lang } from './i18n';
import type { SavingStep } from './race-model';
import type { FieldId } from './savings-view';

export type TileId = 'ciMinutes' | 'waitHours' | 'cpuHours' | 'kwh';

export type GroupId = 'team' | 'pipeline' | 'cost';

/** Every string of the savings calculator in one language. */
export type SavingsCopy = {
  inputs: string;
  groups: Record<GroupId, string>;
  fields: Record<FieldId, string>;
  decrease: (label: string) => string;
  increase: (label: string) => string;
  invalid: string;
  price: string;
  pricing: { label: string; runner: string; names: Record<'github' | 'custom', string> };
  results: string;
  heroUnit: string;
  year: (value: string) => string;
  bars: { title: string; before: string; after: string; unit: string };
  out: Record<TileId, string>;
  tips: { ciMinutes: string; waitHours: string; cpuHours: string; kwh: (watts: string) => string };
  pipelines: (pipelines: string, prRuns: string) => string;
  assumptionsTitle: string;
  assumptions: string;
  method: string;
  steps: string;
  step: Record<SavingStep['id'], string>;
  scenario: string;
  perRun: (peer: string, ours: string, saved: string) => string;
  records: string;
  preview: string;
  previewNote: string;
  noCpu: string;
  runs: (n: number) => string;
};

export const savingsCopy: Record<Lang, SavingsCopy> = {
  en: {
    inputs: 'Your team',
    groups: { team: 'Team', pipeline: 'Pipeline', cost: 'Cost' },
    fields: { engineers: 'Engineers', prsPerDay: 'Pull requests per engineer per day', runsPerPr: 'CI runs per pull request', deploysPerDay: 'Deploys per day', days: 'Working days per month', usdPerMinute: 'USD per runner minute' },
    decrease: (label) => `Decrease: ${label}`,
    increase: (label) => `Increase: ${label}`,
    invalid: 'Enter a number, 0 or more.',
    price: 'GitHub Actions price',
    pricing: { label: 'Runner price', runner: 'Runner machine', names: { github: 'GitHub Actions', custom: 'Own price' } },
    results: 'Saved per month',
    heroUnit: 'of runner time saved per month',
    year: (value) => `≈ ${value} a year`,
    bars: { title: 'Runner minutes a month', before: 'With the peer tools', after: 'With vxc', unit: 'min' },
    out: { ciMinutes: 'CI runner minutes', waitHours: 'Hours engineers wait on CI', cpuHours: 'CPU-hours', kwh: 'kWh of CPU energy' },
    tips: {
      ciMinutes: 'Minutes of runner time you stop paying for: the seconds each pipeline saves, times the pipelines a month.',
      waitHours: 'Hours authors stop waiting on CI: the seconds each pull-request run saves, times the pull-request runs a month.',
      cpuHours: 'Busy CPU time you stop spending: the CPU-seconds each pipeline saves, times the pipelines a month.',
      kwh: (watts) => `The energy of that CPU time, at ${watts} W per busy vCPU.`,
    },
    pipelines: (pipelines, prRuns) => `${pipelines} pipelines a month, ${prRuns} of them on pull requests`,
    assumptionsTitle: 'Assumptions',
    assumptions:
      'Each pipeline runs lint and format once, one after another, on a 4-core Linux runner; deploys run the same pipeline; the author waits on every pull-request run, and the test step runs the packages a change reaches. The seconds are medians of the recorded runs named on each step, on the repository it names, so a larger codebase saves more. CPU energy is 3.76 W per busy vCPU, as the economics model states.',
    method: 'Benchmark methodology',
    steps: 'Pipeline steps, from recorded runs',
    step: { lint: 'Lint', test: 'Test', fmt: 'Format check' },
    scenario: 'Scenario',
    perRun: (peer, ours, saved) => `${peer} → ${ours} per run, ${saved} saved`,
    records: 'records',
    preview: 'Preview',
    previewNote: 'vxtest is in preview: its flags and output can change between releases. Its numbers are recorded runs, and they count in the totals.',
    noCpu: 'No CPU seconds recorded for this scenario: it is left out of CPU-hours and kWh.',
    runs: (n) => `n=${n}`,
  },
  'pt-br': {
    inputs: 'O seu time',
    groups: { team: 'Time', pipeline: 'Pipeline', cost: 'Custo' },
    fields: { engineers: 'Engenheiros', prsPerDay: 'Pull requests por engenheiro por dia', runsPerPr: 'Execuções de CI por pull request', deploysPerDay: 'Deploys por dia', days: 'Dias úteis por mês', usdPerMinute: 'USD por minuto de runner' },
    decrease: (label) => `Diminuir: ${label}`,
    increase: (label) => `Aumentar: ${label}`,
    invalid: 'Digite um número, 0 ou mais.',
    price: 'Preço do GitHub Actions',
    pricing: { label: 'Preço do runner', runner: 'Máquina do runner', names: { github: 'GitHub Actions', custom: 'Preço próprio' } },
    results: 'Economia por mês',
    heroUnit: 'de tempo de runner economizado por mês',
    year: (value) => `≈ ${value} por ano`,
    bars: { title: 'Minutos de runner por mês', before: 'Com as ferramentas comparadas', after: 'Com o vxc', unit: 'min' },
    out: { ciMinutes: 'Minutos de runner de CI', waitHours: 'Horas de engenheiros esperando o CI', cpuHours: 'Horas de CPU', kwh: 'kWh de energia de CPU' },
    tips: {
      ciMinutes: 'Minutos de runner que você deixa de pagar: os segundos que cada pipeline economiza, vezes os pipelines do mês.',
      waitHours: 'Horas que os autores deixam de esperar o CI: os segundos que cada execução de pull request economiza, vezes as execuções de pull request do mês.',
      cpuHours: 'Tempo de CPU ocupada que você deixa de gastar: os segundos de CPU que cada pipeline economiza, vezes os pipelines do mês.',
      kwh: (watts) => `A energia desse tempo de CPU, a ${watts} W por vCPU ocupada.`,
    },
    pipelines: (pipelines, prRuns) => `${pipelines} pipelines por mês, ${prRuns} deles em pull requests`,
    assumptionsTitle: 'Premissas',
    assumptions:
      'Cada pipeline roda lint e formato uma vez, um depois do outro, num runner Linux de 4 núcleos; os deploys rodam o mesmo pipeline; o autor espera cada execução de pull request, e a etapa de testes roda os pacotes que a mudança alcança. Os segundos são medianas das execuções registradas citadas em cada etapa, no repositório que ela cita, então um código maior economiza mais. A energia de CPU é 3,76 W por vCPU ocupada, como diz o modelo econômico.',
    method: 'Metodologia dos benchmarks',
    steps: 'Etapas do pipeline, de execuções registradas',
    step: { lint: 'Lint', test: 'Testes', fmt: 'Checagem de formato' },
    scenario: 'Cenário',
    perRun: (peer, ours, saved) => `${peer} → ${ours} por execução, ${saved} economizados`,
    records: 'registros',
    preview: 'Prévia',
    previewNote: 'O vxtest está em prévia: as flags e a saída podem mudar entre versões. Os números dele são execuções registradas e entram nos totais.',
    noCpu: 'Este cenário não tem segundos de CPU registrados: ele fica de fora das horas de CPU e dos kWh.',
    runs: (n) => `n=${n}`,
  },
};

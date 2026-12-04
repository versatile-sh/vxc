import { spawnSync } from "node:child_process";

const HELP_STATUS = 0;
const TAIL_LINES = 20;

/** Runs `command ...args -h` and returns its stderr; any other exit than the clean `-h` one throws with the status or signal and the last lines of stderr. */
export function helpText(command: string, args: string[], cwd: string): string {
  const run = spawnSync(command, [...args, "-h"], { cwd, encoding: "utf8" });
  if (run.status === HELP_STATUS && !run.signal && !run.error) return run.stderr;
  const how = run.error ? `could not start: ${run.error.message}` : run.signal ? `killed by ${run.signal}` : `exit status ${run.status}`;
  const tail = (run.stderr ?? "").trimEnd().split("\n").slice(-TAIL_LINES).join("\n");
  throw new Error(`${[command, ...args, "-h"].join(" ")} failed (${how}); last ${TAIL_LINES} lines of stderr:\n${tail}`);
}

/** The markdown flag table of `vxlint ...args -h`; throws when the help lists fewer than three flags. */
export function usageTable(command: string, args: string[], cwd: string): string[] {
  const help = helpText(command, args, cwd).replace(/\(default \d+\)/, "(default GOMAXPROCS)");
  const flags = [...help.matchAll(/^ {2}-(\S+)(?: (\S+))?\n\s+(.+)$/gm)].map(([, name, arg, text]) => ({ name: name!, arg: arg ?? "", text: text! }));
  if (flags.length < 3) throw new Error(`vxlint ${args.join(" ")} -h listed ${flags.length} flags`);
  return ["| Flag | Argument | What it does |", "|---|---|---|", ...flags.map((f) => `| \`-${f.name}\` | ${f.arg ? `\`${f.arg}\`` : ""} | ${f.text.replace(/\|/g, "\\|")} |`)];
}

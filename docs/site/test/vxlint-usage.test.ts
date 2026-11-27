import { describe, expect, test } from "bun:test";
import { helpText, usageTable } from "../scripts/vxlint-usage";

const sh = (script: string) => ["-c", script];
const cwd = import.meta.dir;

const flagHelp = [
  "usage: vxlint [flags] [dir]",
  "  -cache-dir string",
  "    \tdirectory of the cache (default: vxc under the user cache directory)",
  "  -config string",
  "    \tconfig file",
  "  -workers int",
  "    \tparallel workers (default 16)",
  "",
].join("\n");

describe("helpText", () => {
  test("returns stderr when -h exits 0, as the flag package does", () => {
    expect(helpText("sh", sh("printf 'usage: x\\n' >&2"), cwd)).toBe("usage: x\n");
  });

  test("throws with the exit status and the last 20 lines of stderr", () => {
    const script = "for i in $(seq 1 25); do echo \"line $i\" >&2; done; exit 2";
    let message = "";
    try {
      helpText("sh", sh(script), cwd);
    } catch (error) {
      message = (error as Error).message;
    }
    expect(message).toContain("exit status 2");
    expect(message).toMatch(/^line 6$/m);
    expect(message).toMatch(/^line 25$/m);
    expect(message).not.toMatch(/^line 5$/m);
  });

  test("throws with the signal when the command is killed", () => {
    expect(() => helpText("sh", sh("kill -9 $$"), cwd)).toThrow(/killed by SIGKILL/);
  });

  test("throws when the command cannot be started", () => {
    expect(() => helpText("/nonexistent/vxlint", [], cwd)).toThrow(/could not start/);
  });
});

describe("usageTable", () => {
  test("renders the flags of a clean -h run as a markdown table", () => {
    const table = usageTable("sh", sh(`printf '%s' '${flagHelp}' >&2`), cwd);
    expect(table).toContain("| `-workers` | `int` | parallel workers (default GOMAXPROCS) |");
    expect(table).toContain("| `-cache-dir` | `string` | directory of the cache (default: vxc under the user cache directory) |");
  });

  test("throws with the failing exit status instead of reporting a flag count", () => {
    expect(() => usageTable("sh", sh("echo 'boom' >&2; exit 1"), cwd)).toThrow(/exit status 1[\s\S]*boom/);
  });

  test("throws when a clean -h run lists fewer than three flags", () => {
    expect(() => usageTable("sh", sh("echo 'usage: x' >&2"), cwd)).toThrow(/listed 0 flags/);
  });
});

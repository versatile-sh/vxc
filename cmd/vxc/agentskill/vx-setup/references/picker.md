# The picker: scope, tools, mode, driver, summary, confirm

The user ticks tools with the host's own structured input, never a wall of chat text. Whatever path ran, the answer ends in `.versatile/setup.json` and the router reads only that file (`vxc agent pick -read`: exit 0 confirmed, 5 saved but not confirmed, 3 corrupt, 1 none). The file is a local note: `vxc agent pick` adds `.versatile/` to `.git/info/exclude`, so it is never committed.

Flow, always in this order: who drives (one), everything or granular (one), tools (many, granular only), mode (one), summary with the cost delta, confirm (yes or no). A "no" saves nothing and changes nothing.

`vxc agent pick -menu-json -repo <repo>` prints the scope, mode and driver options and the tools the repository can use with their one-line gain, so every host shows the same text. `vxc agent pick -summary -tools <t> -mode <m> -driver <d> -repo <repo>` prints the summary to show before the confirm. After the confirm, record the answer: `vxc agent pick -tools <t> -mode <m> -driver <d> -yes -repo <repo>` (`-all` in place of `-tools` for the default set, the rows `-menu-json` marks `in_everything`).

## By host

Gemini CLI and OpenCode rows were read from their official docs on 2026-12-14; Claude Code from its own tool definition; for Codex and Cursor the official docs show no checkbox tool that works in every mode.

| Host | Structured input | How |
|---|---|---|
| Claude Code | `AskUserQuestion` | Question 1: everything or granular. Question 2 (granular): `multiSelect: true`, one option per tool, label the tool name and description its one-line gain, at most four options per question. Question 3: mode and driver, single choice each. Question 4: the summary text as the question, options Go ahead and Stop |
| Gemini CLI | `ask_user` ([docs](https://geminicli.com/docs/tools/ask-user/)) | `questions` of 1 to 4; `type: "choice"` with `multiSelect: true` and 2 to 4 options (label 1 to 5 words, description required), `header` at most 16 characters. Four tools fit exactly; vxaudit and vxprof are not offered; with several options Gemini adds an automatic "All the above", which must be read as all four |
| OpenCode | `question` ([docs](https://opencode.ai/v2/docs/tools/)) | each question has a header, a prompt and choices; `multiple` allows more than one; the user can always type a free answer. dismissing the form cancels the question, and a client that cannot show it gives no answer: then use the fallback |
| Codex, Cursor and any other | no documented checkbox tool that works in every mode | Codex: `request_user_input` appears only in community sources, not in its official docs. Cursor: `AskQuestion` exists in the IDE agent on some models and not in headless or ACP runs. Use the terminal picker |

If the host's tool is missing, refused or cancelled, do not fall back to a chat wall silently: say so and use the terminal picker.

## Terminal picker (any host with a shell the user can see)

```sh
vxc agent pick -repo <repo>
```

It asks everything or granular. Granular shows the checkbox list (`[x]` ticked): the user types the numbers to tick or untick, enter accepts, `q` quits. Then the mode, the driver, the summary and `Go ahead? [y/N]`. Without a terminal it exits 2.

## Non-interactive (scripts, CI, an agent that already knows the answer)

```sh
vxc agent pick -tools vxlint,vxtest -mode fast -driver agent -repo <repo>        # saved, confirmed false, exit 5
vxc agent pick -tools vxlint,vxtest -mode fast -driver agent -yes -repo <repo>   # saved, confirmed true, exit 0
vxc agent pick -all -mode evaluate -driver user -yes -repo <repo>                # the default set (vxlint, vxfmt, vxtest)
```

Without `-yes` the choice is saved as not confirmed and the command exits 5: the caller shows the summary to the user and reruns with `-yes` only on a yes. Tools: `vxlint`, `vxfmt`, `vxtest`, `vtc`, `shinsoku`, `vxaudit`, `vxprof`, `pipeline`, `test-audit`, `bench`; one that does not fit the repository exits 2.

## The cost delta in the summary

The summary states, per picked tool, the direction of the runner-minute change from the measured and published numbers (`references/tools.md`). It is a direction, not a promise: evaluate mode measures the real delta on the user's pipeline and asks again before keeping anything that raises cost.

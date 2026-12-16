# vxprof: built from source, on demand

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). This module is self-contained: load nothing else unless it names the file.

State today: vxprof is on vxc main in the `audit` module. It is not in the release archives nor in `install.sh`, so a user with only the `vxc` binary does not have it.

## What to do

1. Tell the user what it does: it profiles Go tests one by one: `vxprof tests`, `probe`, `bench`, `leaks`, `pgo`, `trace`, `causal`. No published gain: quote no number.
2. On a yes, build it from a vxc checkout at the pinned commit of `references/pins.env`: `go build -o <install dir>/vxprof ./audit/cmd/vxprof`. Ask for the install directory; never overwrite a binary on `PATH`.
3. Read `vxprof -h` before writing any command; use only flags it prints.
4. Run it on demand or on a schedule, never on every pull request: it is slower than the test run it audits.
5. Report the install line and the version of the checkout.

## Done when

- [ ] The user agreed before the build.
- [ ] Every flag used appears in `vxprof -h`.
- [ ] No CI step runs it on every pull request.

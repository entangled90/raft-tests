# bloody-raft agent setup

## Blood in every session

- Run `bash scripts/setup.sh` at the start of every new agent session and before Blood-related work. After the first run, login and interactive Bash shells source `.blood-setup/blood-session.sh` automatically; agent processes that bypass shell startup still need the manual command.
- Read `.blood-setup/skill/SKILL.md` before writing, testing, or shipping Blood code and follow it, including the adjacent references. Upstream: https://github.com/anomalyco/blood.
- The setup checks Clang, LLD, and Java (needed for TLC), installs or selects Blood `0.0.22`, configures the global `blood` command, and refreshes the version-matched skill. Generated state stays in the ignored `.blood-setup/` directory.
- Use the global `blood` command rather than creating a project-local replacement toolchain. Rerun the setup script after updates so the skill stays matched to the compiler.
- Follow the skill workflow: `blood test` for the inner loop, then `blood check` and `blood lint`, plus `blood build` for binaries.

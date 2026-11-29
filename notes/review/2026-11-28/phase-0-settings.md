# Phase 0 — settings for the owner (decisions 10–12; family-wide)

State 2026-11-29: steps 1–3 done (App `sukramj-ha-catalog-regen`), step 5
done except the catalog's new required checks. The calls are those of the
coordinator's script `apply.sh <step>` (session scratchpad). Order:

1. **Owner, by hand: the GitHub App** (decision 12). github.com → Settings →
   Developer settings → GitHub Apps → New: name e.g. `go-ha-catalog-regen`,
   homepage the repository, webhook off; repository permissions **Contents:
   read and write**, **Pull requests: read and write** (Metadata read is
   implied), nothing else, no Workflows; "Only on this account". Install it on
   **go-ha-catalog only**. Generate a private key (.pem) and note the Client
   ID.
2. `catalog-envs` — environments `regen` (protected branches only) and
   `release` (owner as required reviewer, no branch policy: the tag job runs
   on a pull_request event).
3. `CLIENT_ID=… KEY_FILE=…pem catalog-app-secrets` — variable
   `REGEN_APP_CLIENT_ID`, secret `REGEN_APP_PRIVATE_KEY` in both environments.
4. The phase-0 pull requests merge (catalog, go-modbus, and the Dependabot
   branches of go-mqtt, go-hamqtt, go-hamapping).
5. `family` — tag rulesets (catalog without a creation rule, because the App
   creates its tags; the others with creation restricted to admins), immutable
   releases, `enforce_admins`, SHA pinning required, required checks pinned to
   app 15368 including the new jobs (catalog `fuzz`, `codeql (actions)`,
   `codeql (python)`; go-modbus `cover`, `cross-check`; `vuln` stays
   non-blocking in both).
6. A dispatched regeneration (tag `2026.10.4`, force) proves the App path end
   to end; then `catalog-drop-pat` deletes `RELEASE_PAT`.

go-modbus's own `held/phase-0-settings.md` holds the same calls for that
repository in long form.

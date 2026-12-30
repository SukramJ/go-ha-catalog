# Security policy

## Supported versions

Only the latest release of `sukramj.dev/go-ha-catalog` receives fixes. The module
is v0.x: consumers pin an exact version.

## Reporting a vulnerability

Report it privately through GitHub's private vulnerability reporting:
<https://github.com/SukramJ/go-ha-catalog/security/advisories/new>.
Do not open a public issue. Include the version, and the workflow, script
or table concerned with the steps that reproduce it.

## Scope

The module is embedded data and takes no input at run time, so the scope is
its delivery: the workflows and scripts that extract the tables, open the
regeneration pull request, tag and release — for example a way for code that
runs during the extraction to reach a write token or a key, or to change
more than the generated files. In scope as well: a table that does not match
the Home Assistant release it names, and a caller that can change a table
another caller reads.

Out of scope: Home Assistant itself and its Python requirements (report
those to their projects), and what a consumer does with the tables. A wrong
value without a security effect is an ordinary issue.

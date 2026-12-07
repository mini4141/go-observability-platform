# AI usage

Claude Code wrote the first version of the code, scripts, Helm chart and Terraform from `SPECS.md`.
Every change was reviewed by running it: unit tests, the integration tests against the compose stack, the headline trace check, and a real deploy to AWS followed by a verified destroy.
Proof of each run is saved in `proof/`.

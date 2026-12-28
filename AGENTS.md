# LocalOps project instructions

- Follow the user mission and `docs/IMPLEMENTATION_PLAN.md`; preserve existing work.
- Never touch actual host services, containers, processes, firewall, Docker permissions, or persistent user services during tests.
- Use controlled fixtures or disposable environments for management operations.
- Write failing tests before security-sensitive backend behavior, then verify the full relevant suite.
- Keep the main server unprivileged and localhost-bound by default. Fail closed on authentication, origin, host, and authorization checks.
- Update `docs/PROGRESS.md` at meaningful checkpoints. Keep the local, Git-ignored `HANDOVER.md` updated when present; never commit it.
- Commit verified increments; do not claim Version 1 completion until every PRD item is implemented and measured.

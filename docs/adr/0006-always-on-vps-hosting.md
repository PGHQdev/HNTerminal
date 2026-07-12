# 6. Always-on VPS hosting, scale-to-zero rejected

Status: Accepted

## Context

The poller must run on a fixed interval to build a continuous velocity series. Any downtime
holes the series, and derived signals (velocity, heat) cannot exist without stored history. A
host that sleeps or scales to zero would pause the poller.

## Decision

Run on the owner's existing always-on VPS (6 GB RAM, 4 vCPU, 150 GB NVMe), shared with other
apps:

- **Reverse proxy:** Caddy, for automatic TLS and domain routing.
- **Firewall:** ufw, open only on 80, 443, and SSH.
- **Isolation:** each app in its own container with a hard `mem_limit` and restart policy
  `unless-stopped`; per-app system users and secrets with restricted permissions. If a shared
  database is ever used, a separate database and login role per app, never one superuser.

Scale-to-zero and sleeping free tiers are rejected.

## Consequences

- The velocity series stays continuous under normal operation.
- A reboot or OS maintenance pauses the poller and leaves a gap, so maintenance must be timed
  for when a short gap does not matter.

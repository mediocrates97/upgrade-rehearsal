# Use a kubectl port-forward for each Helm HTTP step

## Status

Accepted

## Context

HTTP checks need to reach services in a disposable namespace without
publishing them outside the cluster. A long-lived forward would complicate
cleanup after a failed check, timeout, or interrupt.

## Decision

An HTTP `via` block names a Kubernetes service and port. The Helm target picks
a free loopback port and starts `kubectl port-forward` with the explicit context
and namespace. `execx` streams a bounded notification of command output; the
target waits for kubectl's ready line for that exact port before returning.
The step rewrites only the URL host and port, preserving the scheme, path and
query. It closes the forward after the request on every outcome. Context
cancellation also stops the subprocess. No Kubernetes client dependency is
needed.

## Consequences

Each HTTP step starts a subprocess and briefly reserves a local port, so it is
slower than a shared forward. The scope and ownership are clear, and a ready
line prevents an unrelated local listener from being mistaken for the forward.
HTTPS services must present a certificate valid for the rewritten localhost
host, or use an HTTP endpoint for these checks.

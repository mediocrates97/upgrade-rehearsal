# Measure Compose downtime from stop to health

## Status

Accepted

## Context

An upgrade can pass while leaving the application unavailable long enough
to matter to its operators. Phase durations include image pulls and other
work while the old version is still running, so they cannot describe that
interruption.

## Decision

For Compose upgrades, pull the new image, stop the old deployment, then
start the new configuration. Record the time after the stop command
completes and attach the elapsed interval to the new version's health phase
when its gate passes. The interval is measured on that run's data set and
machine. A missing interval stays unavailable rather than zero. In
particular, Helm does not expose an explicit old-stop event, so the current
runner does not claim Helm downtime.

## Consequences

Compose upgrades now have a deliberate stop between pull and start. The
reported interval excludes image download time but includes target
reconfiguration and health recovery. It may undercount time spent by the
stop command before it returns. History hops use the same measurement.

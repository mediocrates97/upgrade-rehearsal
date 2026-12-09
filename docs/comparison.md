# Choose an upgrade testing tool

Several tools test some part of an upgrade, and they answer different questions: whether an application works across environments, whether a database migration is safe to apply, how to apply one without downtime, and whether an installation with data survives the move between releases. This page says which tool answers which.

## Upgrade Rehearsal

It installs older application releases with Compose or Helm, seeds data, and
checks selected upgrade paths. Choose it when you want a repeatable path
matrix and reports from a [manifest](manifest.md) without writing a test
harness.

## Replicated Compatibility Matrix

[CMX](https://docs.replicated.com/vendor/testing-about) provisions temporary
Kubernetes clusters and VMs, including environments for air-gap testing.
Choose it when you need to vary the installation environment or reproduce a
customer-like cluster. You can run a rehearsal in a cluster it provides.

## Terratest Helm helpers

[Terratest](https://pkg.go.dev/github.com/gruntwork-io/terratest/modules/helm)
gives Go tests functions to install, upgrade, roll back, and inspect Helm
releases. Choose it when you already write Go tests or need direct control
of Helm calls and custom infrastructure assertions.

## Atlas migration linting

[Atlas](https://atlasgo.io/versioned/lint) analyzes migration files for
schema risks such as destructive or data-dependent changes. Choose it for
feedback before running a migration. A rehearsal can then test application
behavior on seeded data after the upgrade.

## pgroll

[pgroll](https://pgroll.com/docs/latest/tutorial) runs PostgreSQL schema
migrations with old and new schema versions available during the transition.
Choose it when the application needs an online schema change or a rollback
while a migration is active. A rehearsal can test the application upgrade
around that migration.

## Hand-written CI scripts

[CI scripts](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/add-scripts)
can express setup and checks specific to your application. Choose them when
the orchestration needs more control than a manifest provides and your team
can maintain path selection, cleanup, and reports.

## Limits

These tools solve different parts of upgrade testing and can be used together.
A rehearsal pass covers only the configured data, target, and checks. Check
each tool's current platform support and terms for your environment.

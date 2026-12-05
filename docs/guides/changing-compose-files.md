# Rehearse releases with different Compose files

Use one Compose file when releases share the same service and volume layout
and a version variable is enough to select the image. Use a per-version file
when a release adds or removes a service, renames an environment variable,
or changes how it runs a dependency such as a database.

## Start with the definitions released upstream

Use a checkout of the application's repository with its release tags
available. Find the Compose file path in each tag and copy the contents
into your scenario directory. The path can differ between tags. For example,
from your scenario directory:

```sh
git -C ../app show v1.9.0:deploy/compose.yaml > compose.v1.yaml
git -C ../app show v2.0.0:compose.yaml > compose.v2.yaml
```

Copy any referenced local files too. `rehearse` resolves the `file` entries
relative to the manifest and uses that directory as the Compose project
directory. Make the referenced paths work from there. Record the source tags
and commit IDs in the scenario's notes, along with any changes made for the
rehearsal, such as supplying isolated ports or volume names.

## Set the file and environment by version

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: app-upgrade
versions:
  - "1.9.0"
  - name: "2.0.0"
    compose:
      file: compose.v2.yaml
    env:
      DB_IMAGE_TAG: "16"
      NEW_DB_NAME: app
target:
  type: compose
  compose:
    file: compose.v1.yaml
    versionEnv: APP_VERSION
    env:
      DB_IMAGE_TAG: "15"
      OLD_DB_NAME: app
```

The first version uses the default file and environment. Version `2.0.0`
uses its own file, overrides `DB_IMAGE_TAG`, and adds `NEW_DB_NAME`. The
new file should use the variable it expects. Keep `APP_VERSION` out of both
environment maps because `rehearse` sets it from the version name. Treat
these values as you would the environment for a local `docker compose` run.

The project name stays the same from install through teardown. For data to
survive, both files must resolve the shared named volume to the same name
and mount it where the new application expects the data. The target removes
retired containers and cleans up volumes declared only in an earlier file.
See [the manifest reference](../manifest.md#identity-and-versions) for the
full syntax and [reports](../reports.md) for the image evidence fields.

## Wait for background work

Run a retrying `afterUpgrade` hook when a release starts a background
migration and a later hop depends on it. Poll an observable completion
condition, such as this status endpoint:

```yaml
hooks:
  afterUpgrade:
    - name: background migration completed
      http:
        url: http://127.0.0.1:18080/migrations/status
        status: 200
        bodyContains: '"state":"complete"'
      retry:
        timeout: 5m
        interval: 10s
```

This hook runs after each hop's health gate and before the path advances.
Choose a check that is safe to repeat and available on the releases covered
by the hook. The step returns when it passes or its timeout expires. The
parent path deadline can end it sooner. The result records the attempts and
the last outcome. The health gate uses its own backoff.

## Run the repository fixture

The [two-file fixture](../../test/e2e/testdata/versioned-compose/rehearsal.yaml)
uses two BusyBox tags, renames a variable, adds a sidecar, and reads the seed
data after the switch. From this repository, run:

```sh
make build
bin/rehearse plan -f test/e2e/testdata/versioned-compose/rehearsal.yaml
bin/rehearse run -f test/e2e/testdata/versioned-compose/rehearsal.yaml \
  --out rehearsal-out/versioned-compose
```

The single path should pass. Open `rehearsal-out/versioned-compose/report.html`
and expand **Image evidence** in the install and upgrade phases to compare
the tags and resolved identities.

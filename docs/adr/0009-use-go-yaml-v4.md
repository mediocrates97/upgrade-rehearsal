# Use YAML organization Go YAML v4

## Status

Accepted

## Context

The manifest needs strict YAML decoding, useful source errors, and a maintained parser. The original go-yaml repository is archived; the YAML organization maintains its successor.

## Decision

Use Apache-2.0-licensed `go.yaml.in/yaml/v4`, currently v4.0.0. The [YAML organization repository](https://github.com/yaml/go-yaml) was active and unarchived when checked in December 2026. Load with known-field and unique-key checks, then parse Go duration strings in the manifest types.

## Consequences

Typos and duplicate keys fail early, while the dependency remains under active maintenance. We accept v4's newer API and must test its behavior at our manifest boundary.
